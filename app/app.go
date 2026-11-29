package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	"roombooking/server/rest"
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
	built := &App{database: database}
	built.handler = rest.NewHandler(rest.Dependencies{
		Readiness:    database,
		Logger:       deps.Logger,
		Random:       deps.Random,
		Now:          deps.Clock,
		ShuttingDown: built.shuttingDown.Load,
	})
	return built, nil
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
