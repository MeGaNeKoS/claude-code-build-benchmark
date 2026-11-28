package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"roombooking/server/rest"
)

const (
	serveWaitLimit = 10 * time.Second
	drainWaitLimit = 5 * time.Second
	drainPollEvery = 10 * time.Millisecond
)

func newTestServing(t *testing.T, handler http.Handler, grace time.Duration, readiness *rest.Readiness) (serving, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	address := listener.Addr().String()
	srv := serving{
		server:    rest.NewHTTPServer(address, handler),
		listener:  listener,
		readiness: readiness,
		logger:    newLogger(io.Discard, slog.LevelInfo),
		grace:     grace,
	}
	return srv, "http://" + address
}

func startUntilStopped(srv serving, ctx context.Context) <-chan error {
	result := make(chan error, 1)
	go func() { result <- srv.untilStopped(ctx) }()
	return result
}

func awaitValue[T any](t *testing.T, values <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-values:
		return value
	case <-time.After(serveWaitLimit):
		t.Fatalf("%s not received within %v", what, serveWaitLimit)
		var zero T
		return zero
	}
}

func awaitReadinessStatus(inProcess http.Handler, want int, limit time.Duration) int {
	deadline := time.Now().Add(limit)
	for {
		recorder := httptest.NewRecorder()
		inProcess.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if recorder.Code == want || time.Now().After(deadline) {
			return recorder.Code
		}
		time.Sleep(drainPollEvery)
	}
}
