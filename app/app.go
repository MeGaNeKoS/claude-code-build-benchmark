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
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db, Accounts: accounts})
	return &Program{Handler: handler, db: db}, nil
}
