package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"roombooking/app"
	"roombooking/infrastructure/config"
)

const (
	exitSuccess   = 0
	exitFailure   = 1
	shutdownGrace = 15 * time.Second
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		logger.Error("configuration invalid", "error", err)
		return exitFailure
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	program, err := app.Build(ctx, cfg, logger, app.Clock{Now: time.Now, After: time.After})
	if err != nil {
		logger.Error("startup failed", "error", err)
		return exitFailure
	}
	defer closeProgram(program, logger)

	jobCtx, cancelJob := context.WithCancel(ctx)
	jobDone := startHousekeeping(jobCtx, program.Housekeeping, logger)

	logger.Info("server starting", "addr", cfg.Addr)
	serveErr := serveUntilStopped(ctx, program.Server)
	cancelJob()
	waitForJob(jobDone, shutdownGrace, logger)
	if serveErr != nil {
		logger.Error("server stopped with an error", "error", serveErr)
		return exitFailure
	}
	logger.Info("server stopped")
	return exitSuccess
}

type backgroundJob interface {
	Run(ctx context.Context)
}

func startHousekeeping(ctx context.Context, job backgroundJob, logger *slog.Logger) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer recoverJobPanic(logger)
		job.Run(ctx)
	}()
	return done
}

func recoverJobPanic(logger *slog.Logger) {
	if recovered := recover(); recovered != nil {
		logger.Error("housekeeping job crashed", "cause", recovered)
	}
}

func waitForJob(done <-chan struct{}, limit time.Duration, logger *slog.Logger) {
	select {
	case <-done:
	case <-time.After(limit):
		logger.Error("housekeeping job did not stop within the shutdown grace period", "limit", limit)
	}
}

func serveUntilStopped(ctx context.Context, server *http.Server) error {
	serveResult := make(chan error, 1)
	go func() {
		serveResult <- server.ListenAndServe()
	}()

	select {
	case err := <-serveResult:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		return stopServer(server)
	}
}

func stopServer(server *http.Server) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return errors.Join(err, server.Close())
	}
	return nil
}

func closeProgram(program *app.Program, logger *slog.Logger) {
	if err := program.Close(); err != nil {
		logger.Error("database close failed", "error", err)
	}
}
