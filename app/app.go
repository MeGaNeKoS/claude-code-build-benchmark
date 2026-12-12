package app

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"room-booking/infrastructure/sqlite"
	accountsrepo "room-booking/repositories/accounts"
	reservationsrepo "room-booking/repositories/reservations"
	"room-booking/server/rest"
	accountsservice "room-booking/services/accounts"
	reservationsservice "room-booking/services/reservations"
)

const startupTimeout = 30 * time.Second

func Run() int {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	stop, releaseSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer releaseSignals()
	if err := run(stop, log); err != nil {
		log.Error("room booking stopped with an error", "error", err)
		return 1
	}
	return 0
}

func run(stop context.Context, log *slog.Logger) (err error) {
	config, err := loadSettings(os.Getenv)
	if err != nil {
		return err
	}
	startup, cancelStartup := context.WithTimeout(stop, startupTimeout)
	defer cancelStartup()
	db, err := sqlite.Open(startup, config.databasePath, config.zone.String())
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	accounts := accountsservice.New(accountsrepo.New(db), rand.Reader, time.Now)
	if err := accounts.ProvisionAdmin(startup, config.admin); err != nil {
		return err
	}
	var accepting atomic.Bool
	ready := func(ctx context.Context) error {
		if !accepting.Load() {
			return errors.New("service is stopping")
		}
		var id int
		return db.QueryRowContext(ctx, "SELECT id FROM settings WHERE id = 1").Scan(&id)
	}
	reservations := reservationsservice.New(reservationsrepo.New(db), config.zone, time.Now)
	handler := rest.New(rest.Dependencies{Accounts: accounts, Reservations: reservations, Ready: ready, Log: log, Now: time.Now, RequestID: rand.Text})
	return serve(stop, serveOptions{listen: config.listen, handler: handler, accepting: &accepting, log: log})
}
