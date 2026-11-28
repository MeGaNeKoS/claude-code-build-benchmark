package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

const childLineBuffer = 256

func buildServerBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), executableName())
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	return binary
}

func executableName() string {
	if runtime.GOOS == "windows" {
		return "server.exe"
	}
	return "server"
}

type serverChild struct {
	cmd     *exec.Cmd
	lines   <-chan string
	stderr  *bytes.Buffer
	exited  chan struct{}
	waitErr error
}

func startServer(t *testing.T, binary string, environment map[string]string) *serverChild {
	t.Helper()
	reader, writer := io.Pipe()
	stderr := &bytes.Buffer{}
	cmd := exec.Command(binary)
	cmd.Env = environmentList(environment)
	cmd.Stdout = writer
	cmd.Stderr = stderr
	prepareInterrupt(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	lines := make(chan string, childLineBuffer)
	child := &serverChild{cmd: cmd, lines: lines, stderr: stderr, exited: make(chan struct{})}
	go sendLines(reader, lines)
	go child.waitForExit(writer)
	t.Cleanup(func() { child.stopIfRunning(t) })
	return child
}

func environmentList(values map[string]string) []string {
	list := make([]string, 0, len(values))
	for name, value := range values {
		list = append(list, name+"="+value)
	}
	return list
}

func sendLines(reader io.Reader, lines chan<- string) {
	defer close(lines)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lines <- scanner.Text()
	}
}

func (c *serverChild) waitForExit(stdout *io.PipeWriter) {
	c.waitErr = c.cmd.Wait()
	_ = stdout.Close()
	close(c.exited)
}

func (c *serverChild) stopIfRunning(t *testing.T) {
	t.Helper()
	select {
	case <-c.exited:
	default:
		if err := c.cmd.Process.Kill(); err != nil {
			t.Logf("kill server: %v", err)
		}
		<-c.exited
	}
}

func (c *serverChild) awaitExit(t *testing.T, limit time.Duration) int {
	t.Helper()
	select {
	case <-c.exited:
	case <-time.After(limit):
		t.Fatalf("server still running after %v", limit)
	}
	if c.cmd.ProcessState == nil {
		t.Fatalf("server state unavailable: %v", c.waitErr)
	}
	return c.cmd.ProcessState.ExitCode()
}

func (c *serverChild) awaitLogLine(t *testing.T, limit time.Duration, wanted func(map[string]any) bool) map[string]any {
	t.Helper()
	deadline := time.After(limit)
	for {
		select {
		case raw, open := <-c.lines:
			if !open {
				t.Fatalf("stdout ended before the wanted line; stderr: %s", c.stderr.String())
			}
			line := decodeJSONLine(t, raw)
			if wanted(line) {
				return line
			}
		case <-deadline:
			t.Fatalf("wanted log line not seen within %v", limit)
		}
	}
}

func (c *serverChild) awaitLogLinesUntil(t *testing.T, limit time.Duration, complete func([]map[string]any) bool) []map[string]any {
	t.Helper()
	var seen []map[string]any
	deadline := time.After(limit)
	for !complete(seen) {
		select {
		case raw, open := <-c.lines:
			if !open {
				t.Fatalf("stdout ended before the wanted lines; stderr: %s", c.stderr.String())
			}
			seen = append(seen, decodeJSONLine(t, raw))
		case <-deadline:
			t.Fatalf("wanted log lines not seen within %v", limit)
		}
	}
	return seen
}

func anyRecord(records []map[string]any, wanted func(map[string]any) bool) bool {
	for _, record := range records {
		if wanted(record) {
			return true
		}
	}
	return false
}

func decodeJSONLine(t *testing.T, raw string) map[string]any {
	t.Helper()
	var line map[string]any
	if err := json.Unmarshal([]byte(raw), &line); err != nil {
		t.Fatalf("stdout line is not JSON: %q", raw)
	}
	return line
}

func messageIs(message string) func(map[string]any) bool {
	return func(line map[string]any) bool {
		return line["msg"] == message
	}
}

func levelIs(level string) func(map[string]any) bool {
	return func(line map[string]any) bool {
		return line["level"] == level
	}
}

func requestRouteIs(route string) func(map[string]any) bool {
	return func(line map[string]any) bool {
		return line["msg"] == "request" && line["route"] == route
	}
}
