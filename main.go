package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"

	"roombooking/app"
	"roombooking/infrastructure/config"
)

const (
	exitFailure       = 1
	readHeaderTimeout = 5 * time.Second
)

func main() {
	os.Exit(run(context.Background(), os.LookupEnv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, lookupEnv func(string) (string, bool), stdout, stderr io.Writer) int {
	cfg, err := config.Load(lookupEnv)
	if err != nil {
		return reportFailure(stderr, err)
	}
	logger := slog.New(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	program, err := app.Build(ctx, cfg, app.Dependencies{Clock: time.Now, Random: rand.Reader, Logger: logger})
	if err != nil {
		logger.ErrorContext(ctx, "build failed", "error", err)
		return 1
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.ListenAddr)
	if err != nil {
		logger.ErrorContext(ctx, "listen failed", "error", err)
		return closeAndFail(ctx, logger, program)
	}
	logger.InfoContext(ctx, "listening", "addr", listener.Addr().String())
	server := &http.Server{Handler: program.Handler(), ReadHeaderTimeout: readHeaderTimeout}
	serveErr := server.Serve(listener)
	if closeErr := program.Close(); closeErr != nil {
		logger.ErrorContext(ctx, "close failed", "error", closeErr)
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		return 0
	}
	logger.ErrorContext(ctx, "serve failed", "error", serveErr)
	return 1
}

func closeAndFail(ctx context.Context, logger *slog.Logger, program *app.App) int {
	if closeErr := program.Close(); closeErr != nil {
		logger.ErrorContext(ctx, "close failed", "error", closeErr)
	}
	return exitFailure
}

func reportFailure(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintln(stderr, err)
	return exitFailure
}
