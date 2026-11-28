package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsrepo "roombooking/repositories/accounts"
	bookingrepo "roombooking/repositories/booking"
	"roombooking/server/rest"
	"roombooking/services/accounts"
	"roombooking/services/booking"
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
	accountService, err := newAccountService(db)
	if err != nil {
		return err
	}
	if err := accountService.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return adminConfigError(err)
	}
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return err
	}
	readiness := rest.NewReadiness(db.PingContext)
	handler := rest.NewHandler(rest.Dependencies{
		Logger:    logger,
		Readiness: readiness,
		Location:  cfg.Location,
		Accounts:  accountService,
		Booking:   newBookingService(db, accountService, cfg.Location),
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

func newBookingService(db *sql.DB, accountService *accounts.Service, location *time.Location) *booking.Service {
	return booking.NewService(booking.Deps{
		Store:    bookingrepo.New(db),
		Now:      time.Now,
		NewID:    rand.Text,
		Location: location,
		Emails:   accountService,
	})
}

var adminVariables = map[string]string{
	accounts.FieldEmail:    config.VarAdminEmail,
	accounts.FieldPassword: config.VarAdminPassword,
}

func adminConfigError(err error) error {
	var validation *accounts.ValidationError
	if !errors.As(err, &validation) {
		return err
	}
	refusals := make([]string, 0, len(validation.Fields))
	for _, problem := range validation.Fields {
		variable, known := adminVariables[problem.Field]
		if !known {
			return err
		}
		refusals = append(refusals, fmt.Sprintf("%s: %s", variable, problem.Code))
	}
	return fmt.Errorf("admin account from configuration refused: %s", strings.Join(refusals, ", "))
}

func newLogger(output io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level}))
}

func closeDatabase(logger *slog.Logger, db *sql.DB) {
	if err := db.Close(); err != nil {
		logger.Error("database not closed", "error", err)
	}
}
