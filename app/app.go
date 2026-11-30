package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"runtime"
	"time"

	"roombooking/infrastructure/config"
	"roombooking/infrastructure/sqlite"
	accountsstore "roombooking/repositories/accounts"
	schedulingstore "roombooking/repositories/scheduling"
	"roombooking/server/jobs"
	"roombooking/server/rest"
	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

type Program struct {
	Server       *http.Server
	Housekeeping *jobs.Housekeeping
	database     *sql.DB
}

type Clock struct {
	Now   func() time.Time
	After func(time.Duration) <-chan time.Time
}

func Build(ctx context.Context, cfg config.Config, logger *slog.Logger, clock Clock) (*Program, error) {
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	accounts, err := newAccountsService(ctx, db, cfg, clock)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	scheduling := schedulingservice.NewService(schedulingservice.ServiceConfig{Store: schedulingstore.NewStore(db), Accounts: accounts, Now: clock.Now, Location: cfg.Location})
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db, Now: clock.Now, Location: cfg.Location, Accounts: accounts, Scheduling: scheduling})
	housekeeping := jobs.NewHousekeeping(jobs.HousekeepingConfig{Accounts: accounts, Scheduling: scheduling, Now: clock.Now, After: clock.After, Logger: logger})
	return &Program{
		Server:       rest.NewServer(cfg.Addr, handler, logger),
		Housekeeping: housekeeping,
		database:     db,
	}, nil
}

func newAccountsService(ctx context.Context, db *sql.DB, cfg config.Config, clock Clock) (*accountsservice.Service, error) {
	adminEmail, err := accountsservice.ParseEmail(cfg.AdminEmail)
	if err != nil {
		return nil, adminEmailVariableError(err)
	}
	service := accountsservice.NewService(accountsservice.ServiceConfig{
		Store:               accountsstore.NewStore(db),
		Random:              rand.Reader,
		Now:                 clock.Now,
		MaxConcurrentHashes: runtime.GOMAXPROCS(0),
		AdminEmail:          adminEmail,
	})
	if err := ensureAdmin(ctx, service, cfg.AdminPassword); err != nil {
		return nil, err
	}
	return service, nil
}

func adminEmailVariableError(err error) error {
	var problem accountsservice.FieldProblem
	if !errors.As(err, &problem) {
		return err
	}
	return &config.VariableError{Name: config.AdminEmailVariable, Reason: problem.Reason}
}

func ensureAdmin(ctx context.Context, service *accountsservice.Service, password string) error {
	err := service.EnsureAdmin(ctx, password)
	var invalid *accountsservice.InvalidInputError
	if errors.As(err, &invalid) {
		return &config.VariableError{Name: config.AdminPasswordVariable, Reason: invalid.Problems[0].Reason}
	}
	return err
}

func (p *Program) Close() error {
	return p.database.Close()
}
