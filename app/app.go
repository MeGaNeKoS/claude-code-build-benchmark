package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsstore "roombooking/repositories/accounts"
	schedulingstore "roombooking/repositories/scheduling"
	"roombooking/server/rest"
	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now()
}

type Program struct {
	Handler http.Handler
	db      *sql.DB
}

func (p *Program) Close() error {
	return p.db.Close()
}

func Build(ctx context.Context, cfg config.Config, clock Clock, logger *slog.Logger) (*Program, error) {
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	hasher := accountsservice.NewPasswordHasher(runtime.NumCPU(), rand.Reader)
	accounts := accountsservice.NewService(accountsstore.NewStore(db), hasher, clock, rand.Reader)
	admin := accountsservice.AdminCredentials{Email: cfg.AdminEmail, Password: cfg.AdminPassword}
	if err := accounts.EnsureAdmin(ctx, admin); err != nil {
		return nil, closeAfterBuildFailure(db, adminConfigError(err))
	}
	grid := schedulingservice.NewGrid(cfg.Location)
	scheduling := schedulingservice.NewService(schedulingstore.NewStore(db), clock, grid, accounts)
	handler := rest.NewHandler(rest.Dependencies{
		Logger:     logger,
		Readiness:  db,
		Accounts:   accounts,
		Scheduling: scheduling,
		Location:   cfg.Location,
	})
	return &Program{Handler: handler, db: db}, nil
}

func adminConfigError(err error) error {
	switch {
	case errors.Is(err, accountsservice.ErrInvalidEmail):
		return config.VariableError{Name: config.AdminEmailVariable, Reason: "is not a plain email address"}
	case errors.Is(err, accountsservice.ErrPasswordLength):
		return config.VariableError{Name: config.AdminPasswordVariable, Reason: "must be 12 to 128 characters"}
	}
	return fmt.Errorf("ensure admin account: %w", err)
}

func closeAfterBuildFailure(db *sql.DB, cause error) error {
	if closeErr := db.Close(); closeErr != nil {
		return errors.Join(cause, fmt.Errorf("close database: %w", closeErr))
	}
	return cause
}
