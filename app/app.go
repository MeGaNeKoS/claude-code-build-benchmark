package app

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	"roombooking/server/rest"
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
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db})
	return &Program{Handler: handler, db: db}, nil
}
