package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsrepo "roombooking/repositories/accounts"
	"roombooking/server/rest"
	"roombooking/services/accounts"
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
	accountService, err := newAccountService(db)
	if err != nil {
		return err
	}
	readiness := rest.NewReadiness(db.PingContext)
	handler := rest.NewHandler(rest.Dependencies{
		Logger:    logger,
		Readiness: readiness,
		Location:  cfg.Location,
		Accounts:  accountService,
	})
	srv := serving{
		server:    rest.NewHTTPServer(cfg.ListenAddr, handler),
		listener:  listener,
		readiness: readiness,
		logger:    logger,
		grace:     shutdownGrace,
	}
	return srv.untilStopped(ctx)
}

func newAccountService(db *sql.DB) (*accounts.Service, error) {
	return accounts.NewService(accounts.Deps{
		Store:          accountsrepo.New(db),
		Now:            time.Now,
		Random:         rand.Reader,
		HashIterations: accounts.ProductionHashIterations,
		HashSlots:      runtime.NumCPU(),
	})
}

func newLogger(output io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level}))
}

func closeDatabase(logger *slog.Logger, db *sql.DB) {
	if err := db.Close(); err != nil {
		logger.Error("database not closed", "error", err)
	}
}
