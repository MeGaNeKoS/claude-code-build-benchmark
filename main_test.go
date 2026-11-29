package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

const (
	drainGraceForTest         = 200 * time.Millisecond
	requestReachLimit         = 5 * time.Second
	serveReturnLimit          = 2 * time.Second
	clientReturnLimit         = 5 * time.Second
	listenAddressForTest      = "127.0.0.1:0"
	serverHeaderLimitForTest  = 5 * time.Second
	drainedBody               = "drained"
	drainObserveWindowForTest = 200 * time.Millisecond
)

func TestServeDrainsRequestWhoseHandlerIsRunning(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	releaseHandler := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseHandler)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, drainedBody)
	})
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", listenAddressForTest)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	served := make(chan error, 1)
	go func() {
		served <- serve(ctx, &http.Server{Handler: handler, ReadHeaderTimeout: serverHeaderLimitForTest}, listener, shutdownGrace, func() {}, logger)
	}()
	fetched := make(chan fetchResult, 1)
	go func() {
		fetched <- fetch("http://" + listener.Addr().String() + "/")
	}()

	select {
	case <-entered:
	case <-time.After(requestReachLimit):
		t.Fatalf("request did not reach the handler within %s", requestReachLimit)
	}
	cancel()

	select {
	case err := <-served:
		t.Fatalf("serve returned while the handler was still running: %v", err)
	case <-time.After(drainObserveWindowForTest):
	}
	releaseHandler()

	select {
	case result := <-fetched:
		if result.err != nil {
			t.Fatalf("request failed during drain: %v", result.err)
		}
		if result.status != http.StatusOK || result.body != drainedBody {
			t.Errorf("drained response = %d %q, want %d %q", result.status, result.body, http.StatusOK, drainedBody)
		}
	case <-time.After(clientReturnLimit):
		t.Fatalf("client did not get its response within %s", clientReturnLimit)
	}
	select {
	case err := <-served:
		if err != nil {
			t.Errorf("serve returned %v after a full drain, want nil", err)
		}
	case <-time.After(serveReturnLimit):
		t.Fatalf("serve did not return within %s after the handler finished", serveReturnLimit)
	}
}

func TestServeCutsRequestsStillRunningAfterGrace(t *testing.T) {
	reached := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() {
		close(release)
	})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(reached)
		<-release
	})
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", listenAddressForTest)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	served := make(chan error, 1)
	go func() {
		served <- serve(ctx, &http.Server{Handler: handler, ReadHeaderTimeout: serverHeaderLimitForTest}, listener, drainGraceForTest, func() {}, logger)
	}()
	clientDone := make(chan error, 1)
	go func() {
		clientDone <- getWithoutResponse("http://" + listener.Addr().String() + "/")
	}()

	select {
	case <-reached:
	case <-time.After(requestReachLimit):
		t.Fatalf("request did not reach the handler within %s", requestReachLimit)
	}
	cancel()

	select {
	case err := <-served:
		if err != nil {
			t.Errorf("serve returned %v after a cut drain, want nil", err)
		}
	case <-time.After(serveReturnLimit):
		t.Fatalf("serve did not return within %s of the signal", serveReturnLimit)
	}
	select {
	case err := <-clientDone:
		if err == nil {
			t.Errorf("request still running after the grace got a response, want it cut")
		}
	case <-time.After(clientReturnLimit):
		t.Fatalf("client did not see its request fail within %s", clientReturnLimit)
	}
}

type fetchResult struct {
	status int
	body   string
	err    error
}

func fetch(url string) fetchResult {
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return fetchResult{err: err}
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fetchResult{err: err}
	}
	body, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	if readErr != nil {
		return fetchResult{status: response.StatusCode, err: readErr}
	}
	if closeErr != nil {
		return fetchResult{status: response.StatusCode, err: closeErr}
	}
	return fetchResult{status: response.StatusCode, body: string(body)}
}

func getWithoutResponse(url string) error {
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	return response.Body.Close()
}
