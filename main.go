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
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"roombooking/app"
	"roombooking/infrastructure/config"
	"roombooking/server/rest"
)

const (
	exitFailure   = 1
	shutdownGrace = 15 * time.Second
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
		return exitFailure
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.ListenAddr)
	if err != nil {
		logger.ErrorContext(ctx, "listen failed", "error", err)
		return closeAndFail(ctx, logger, program)
	}
	signalCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.InfoContext(ctx, "listening", "addr", listener.Addr().String())
	serveErr := serve(signalCtx, rest.NewServer(program.Handler(), logger), listener, shutdownGrace, program.BeginShutdown, logger)
	closeErr := program.Close()
	if err := errors.Join(serveErr, closeErr); err != nil {
		logger.ErrorContext(ctx, "shutdown failed", "error", err)
		return exitFailure
	}
	logger.InfoContext(ctx, "stopped")
	return 0
}

func serve(ctx context.Context, server *http.Server, listener net.Listener, grace time.Duration, beginShutdown func(), logger *slog.Logger) error {
	serving := make(chan error, 1)
	go func() {
		serving <- server.Serve(listener)
	}()
	select {
	case err := <-serving:
		return err
	case <-ctx.Done():
	}

	beginShutdown()
	drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := server.Shutdown(drainCtx); errors.Is(err, context.DeadlineExceeded) {
		logger.ErrorContext(ctx, "drain cut at grace", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			return closeErr
		}
	} else if err != nil {
		return err
	}
	return servedResult(<-serving)
}

func servedResult(serveErr error) error {
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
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
