package app

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	"roombooking/server/rest"
)

type Program struct {
	Server   *http.Server
	database *sql.DB
}

func Build(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Program, error) {
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db})
	return &Program{
		Server:   rest.NewServer(cfg.Addr, handler, logger),
		database: db,
	}, nil
}

func (p *Program) Close() error {
	return p.database.Close()
}
