package testapp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

const (
	binaryName              = "roombooking"
	listeningMessage        = "listening"
	processExitLimit        = 20 * time.Second
	processListenLimit      = 20 * time.Second
	stopWaitLimit           = 10 * time.Second
	moduleRootUpLevels      = 2
	windowsExecutableSuffix = ".exe"
)

type builtBinary struct {
	once sync.Once
	dir  string
	path string
	err  error
}

var binary builtBinary

func BinaryPath(tb testing.TB) string {
	tb.Helper()
	binary.once.Do(func() {
		binary.dir, binary.path, binary.err = buildBinary()
	})
	if binary.err != nil {
		tb.Fatalf("build binary: %v", binary.err)
	}
	return binary.path
}

func RemoveBuiltBinary() error {
	if binary.dir == "" {
		return nil
	}
	return os.RemoveAll(binary.dir)
}

func buildBinary() (string, string, error) {
	dir, err := os.MkdirTemp("", "roombooking-binary-")
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(dir, binaryName+executableSuffix())
	build := exec.CommandContext(context.Background(), "go", "build", "-o", path, ".") //nolint:gosec // fixed arguments; the path is a directory this package created
	build.Dir = moduleRoot()
	if output, err := build.CombinedOutput(); err != nil {
		return dir, "", fmt.Errorf("go build: %w: %s", err, output)
	}
	return dir, path, nil
}

func executableSuffix() string {
	if runtime.GOOS == "windows" {
		return windowsExecutableSuffix
	}
	return ""
}

func moduleRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Dir(thisFile)
	for range moduleRootUpLevels {
		root = filepath.Dir(root)
	}
	return root
}

type Exit struct {
	Code     int
	Stderr   string
	Messages []string
}

func RunToExit(tb testing.TB, env []string) Exit {
	tb.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), processExitLimit)
	defer cancel()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, BinaryPath(tb)) //nolint:gosec // runs the binary this package built
	cmd.Env = env
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		tb.Fatalf("binary did not exit within %s; stderr: %s", processExitLimit, stderr.String())
	}
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		tb.Fatalf("run binary: %v", err)
	}
	code := 0
	if exitErr != nil {
		code = exitErr.ExitCode()
	}
	return Exit{Code: code, Stderr: stderr.String()}
}

type Server struct {
	BaseURL string
	running *runningBinary
}

type logLine struct {
	Msg  string `json:"msg"`
	Addr string `json:"addr"`
}

type runningBinary struct {
	cmd        *exec.Cmd
	stderr     bytes.Buffer
	stdoutDone chan struct{}
	messages   []string
	waitOnce   sync.Once
	waitErr    error
}

func (r *runningBinary) wait() error {
	r.waitOnce.Do(func() {
		r.waitErr = r.cmd.Wait()
	})
	return r.waitErr
}

func StartBinary(tb testing.TB, env []string) *Server {
	tb.Helper()
	running := &runningBinary{cmd: exec.CommandContext(context.Background(), BinaryPath(tb)), stdoutDone: make(chan struct{})} //nolint:gosec // runs the binary this package built
	running.cmd.Env = env
	running.cmd.SysProcAttr = childSysProcAttr()
	running.cmd.Stderr = &running.stderr
	stdout, err := running.cmd.StdoutPipe()
	if err != nil {
		tb.Fatalf("pipe binary stdout: %v", err)
	}
	if err := running.cmd.Start(); err != nil {
		tb.Fatalf("start binary: %v", err)
	}
	addresses := make(chan string, 1)
	go running.readStdout(stdout, addresses)
	tb.Cleanup(func() {
		running.stop(tb)
	})
	select {
	case addr := <-addresses:
		return &Server{BaseURL: "http://" + addr, running: running}
	case <-running.stdoutDone:
		exitErr := running.wait()
		tb.Fatalf("binary exited before logging %q (%v); stderr: %s", listeningMessage, exitErr, running.stderr.String())
		return nil
	case <-time.After(processListenLimit):
		tb.Fatalf("binary did not log %q within %s", listeningMessage, processListenLimit)
		return nil
	}
}

func (r *runningBinary) readStdout(stdout io.Reader, addresses chan<- string) {
	defer close(r.stdoutDone)
	scanner := bufio.NewScanner(stdout)
	reported := false
	for scanner.Scan() {
		var line logLine
		if err := json.Unmarshal(scanner.Bytes(), &line); err != nil {
			continue
		}
		r.messages = append(r.messages, line.Msg)
		if line.Msg == listeningMessage && !reported {
			addresses <- line.Addr
			reported = true
		}
	}
}

func (s *Server) Interrupt(tb testing.TB) {
	tb.Helper()
	if err := sendInterrupt(s.running.cmd.Process); err != nil {
		tb.Fatalf("send interrupt to binary: %v", err)
	}
}

func (s *Server) WaitExit(tb testing.TB) Exit {
	tb.Helper()
	select {
	case <-s.running.stdoutDone:
	case <-time.After(processExitLimit):
		tb.Fatalf("binary did not exit within %s; stderr: %s", processExitLimit, s.running.stderr.String())
	}
	code := 0
	if err := s.running.wait(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			tb.Fatalf("wait for binary: %v", err)
		}
		code = exitErr.ExitCode()
	}
	return Exit{Code: code, Stderr: s.running.stderr.String(), Messages: s.running.messages}
}

func (r *runningBinary) stop(tb testing.TB) {
	select {
	case <-r.stdoutDone:
	default:
		killErr := r.cmd.Process.Kill()
		select {
		case <-r.stdoutDone:
		case <-time.After(stopWaitLimit):
			tb.Errorf("binary did not stop within %s after kill (%v)", stopWaitLimit, killErr)
		}
	}
	if err := r.wait(); err != nil && !errors.As(err, new(*exec.ExitError)) {
		tb.Errorf("wait for binary: %v", err)
	}
}
