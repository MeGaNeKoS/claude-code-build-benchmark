package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	"roombooking/server/rest"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.LookupEnv, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, lookup config.LookupFunc, logOutput io.Writer) error {
	cfg, err := config.Load(lookup)
	if err != nil {
		return err
	}
	logger := newLogger(logOutput, cfg.LogLevel)
	slog.SetDefault(logger)
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		logger.Error("database not opened", "error", err)
		return err
	}
	defer closeDatabase(logger, db)
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return err
	}
	readiness := rest.NewReadiness(db.PingContext)
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: readiness})
	srv := serving{
		server:    rest.NewHTTPServer(cfg.ListenAddr, handler),
		listener:  listener,
		readiness: readiness,
		logger:    logger,
		grace:     shutdownGrace,
	}
	return srv.untilStopped(ctx)
}

func newLogger(output io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level}))
}

func closeDatabase(logger *slog.Logger, db *sql.DB) {
	if err := db.Close(); err != nil {
		logger.Error("database not closed", "error", err)
	}
}
