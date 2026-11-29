package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"roombooking/app"
	"roombooking/infrastructure/config"
	"roombooking/server/rest"
)

const (
	exitOK              = 0
	exitFailed          = 1
	shutdownGracePeriod = 15 * time.Second
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		logger.Error("configuration refused", "error", err.Error())
		return exitFailed
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	program, err := app.Build(ctx, cfg, app.SystemClock{}, logger)
	if err != nil {
		logger.Error("startup failed", "error", err.Error())
		return exitFailed
	}
	defer closeProgram(program, logger)
	server := rest.NewServer(cfg.Addr, program.Handler)
	return serveUntilStopped(ctx, server, logger)
}

func closeProgram(program *app.Program, logger *slog.Logger) {
	if err := program.Close(); err != nil {
		logger.Error("closing database failed", "error", err.Error())
	}
}

func serveUntilStopped(ctx context.Context, server *http.Server, logger *slog.Logger) int {
	listenResult := make(chan error, 1)
	go func() {
		listenResult <- server.ListenAndServe()
	}()
	logger.Info("listening", "addr", server.Addr)
	select {
	case err := <-listenResult:
		logger.Error("serving stopped", "error", err.Error())
		return exitFailed
	case <-ctx.Done():
		return shutDownGracefully(server, logger)
	}
}

func shutDownGracefully(server *http.Server, logger *slog.Logger) int {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("requests still running were cut", "error", err.Error())
		if closeErr := server.Close(); closeErr != nil {
			logger.Error("closing server failed", "error", closeErr.Error())
		}
		return exitFailed
	}
	logger.Info("stopped")
	return exitOK
}
