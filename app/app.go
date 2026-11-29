package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsstore "roombooking/repositories/accounts"
	"roombooking/server/rest"
	accountsservice "roombooking/services/accounts"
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
	accounts := accountsservice.NewService(accountsstore.NewStore(db), rand.Reader, time.Now, runtime.GOMAXPROCS(0))
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db, Now: time.Now, Location: cfg.Location, Accounts: accounts})
	return &Program{
		Server:   rest.NewServer(cfg.Addr, handler, logger),
		database: db,
	}, nil
}

func (p *Program) Close() error {
	return p.database.Close()
}
