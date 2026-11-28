package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"roombooking/server/rest"
)

func TestUntilStoppedCutsRequestStillRunningAfterGrace(t *testing.T) {
	const grace = 200 * time.Millisecond
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	handlerStarted := make(chan struct{})
	routes := http.NewServeMux()
	routes.HandleFunc("GET /blocked", func(http.ResponseWriter, *http.Request) {
		close(handlerStarted)
		<-release
	})
	readiness := rest.NewReadiness(func(context.Context) error { return nil })
	srv, baseURL := newTestServing(t, routes, grace, readiness)
	stopCtx, stop := context.WithCancel(context.Background())
	defer stop()
	served := startUntilStopped(srv, stopCtx)
	clientErr := make(chan error, 1)
	go func() {
		response, err := http.Get(baseURL + "/blocked")
		if err == nil {
			_ = response.Body.Close()
		}
		clientErr <- err
	}()
	awaitValue(t, handlerStarted, "blocked request start")

	stopped := time.Now()
	stop()
	err := awaitValue(t, served, "untilStopped result")
	elapsed := time.Since(stopped)

	if err == nil || !strings.Contains(err.Error(), "grace period") {
		t.Fatalf("untilStopped = %v, want an error naming the grace period", err)
	}
	if limit := grace + time.Second; elapsed > limit {
		t.Fatalf("untilStopped returned after %v, want within %v", elapsed, limit)
	}
	if clientFailure := awaitValue(t, clientErr, "client result"); clientFailure == nil {
		t.Fatal("blocked request completed; want it cut")
	}
}
