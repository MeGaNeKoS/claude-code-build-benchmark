package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsrepo "roombooking/repositories/accounts"
	bookingrepo "roombooking/repositories/booking"
	"roombooking/server/rest"
	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type Dependencies struct {
	Clock  func() time.Time
	Random io.Reader
	Logger *slog.Logger
}

type App struct {
	database     *sql.DB
	handler      http.Handler
	shuttingDown atomic.Bool
}

func Build(ctx context.Context, cfg config.Config, deps Dependencies) (*App, error) {
	database, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	if err := sqlite.Migrate(ctx, database); err != nil {
		return nil, errors.Join(err, database.Close())
	}
	accountService := accounts.NewService(accountsrepo.NewStore(database), deps.Clock, deps.Random)
	if err := accountService.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return nil, errors.Join(adminSetupError(err), database.Close())
	}
	roomService := booking.NewService(booking.Dependencies{
		Store:    bookingrepo.NewStore(database),
		Clock:    deps.Clock,
		Location: cfg.Location,
		Emails:   accountService,
	})
	built := &App{database: database}
	built.handler = rest.NewHandler(rest.Dependencies{
		Readiness:    database,
		Logger:       deps.Logger,
		Random:       deps.Random,
		Now:          deps.Clock,
		ShuttingDown: built.shuttingDown.Load,
		Accounts:     accountService,
		Rooms:        roomService,
		Location:     cfg.Location,
	})
	return built, nil
}

var adminVariableByField = map[string]string{
	"email":    config.EnvAdminEmail,
	"password": config.EnvAdminPassword,
}

func adminSetupError(err error) error {
	var validation *accounts.ValidationError
	if !errors.As(err, &validation) {
		return fmt.Errorf("set up admin account: %w", err)
	}
	variableErrors := make([]error, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		variableErrors = append(variableErrors, &config.VariableError{Name: adminVariableByField[field.Field], Reason: field.Reason})
	}
	return errors.Join(variableErrors...)
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) BeginShutdown() {
	a.shuttingDown.Store(true)
}

func (a *App) Close() error {
	return a.database.Close()
}
