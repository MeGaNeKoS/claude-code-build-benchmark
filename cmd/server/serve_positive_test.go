package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"roombooking/server/rest"
)

func TestUntilStoppedDrainsReadinessAndFinishesInFlightRequest(t *testing.T) {
	readiness := rest.NewReadiness(func(context.Context) error { return nil })
	inProcess := rest.NewHandler(rest.Dependencies{Logger: newLogger(io.Discard, slog.LevelInfo), Readiness: readiness})
	slowStarted := make(chan struct{})
	stopRequested := make(chan struct{})
	readinessDuringDrain := make(chan int, 1)
	routes := http.NewServeMux()
	routes.HandleFunc("GET /slow", func(w http.ResponseWriter, _ *http.Request) {
		close(slowStarted)
		<-stopRequested
		readinessDuringDrain <- awaitReadinessStatus(inProcess, http.StatusServiceUnavailable, drainWaitLimit)
		w.WriteHeader(http.StatusOK)
	})
	srv, baseURL := newTestServing(t, routes, shutdownGrace, readiness)
	stopCtx, stop := context.WithCancel(context.Background())
	defer stop()
	served := startUntilStopped(srv, stopCtx)
	slowStatus := make(chan int, 1)
	go func() {
		response, err := http.Get(baseURL + "/slow")
		if err != nil {
			slowStatus <- 0
			return
		}
		defer closeBody(t, response.Body)
		slowStatus <- response.StatusCode
	}()
	awaitValue(t, slowStarted, "slow request start")

	stop()
	close(stopRequested)

	if status := awaitValue(t, readinessDuringDrain, "readiness during drain"); status != http.StatusServiceUnavailable {
		t.Fatalf("readiness during drain = %d, want %d", status, http.StatusServiceUnavailable)
	}
	if status := awaitValue(t, slowStatus, "slow response"); status != http.StatusOK {
		t.Fatalf("slow response = %d, want %d", status, http.StatusOK)
	}
	if err := awaitValue(t, served, "untilStopped result"); err != nil {
		t.Fatalf("untilStopped = %v, want nil", err)
	}
}
