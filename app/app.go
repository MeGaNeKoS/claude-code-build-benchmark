package app

import (
	"context"
	"crypto/rand"
	"errors"
	"room-booking/infrastructure/config"
	"room-booking/infrastructure/database"
	accountstore "room-booking/repositories/accounts"
	bookingstore "room-booking/repositories/booking"
	"room-booking/server/rest"
	"room-booking/services/accounts"
	"room-booking/services/booking"
	"time"
)

func Run(args []string) (err error) {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pools, err := database.Open(ctx, settings.Path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, pools.Close()) }()
	if len(args) == 1 && args[0] == "rollback" {
		return pools.Rollback(ctx)
	}
	if len(args) > 0 {
		return errors.New("usage: room-booking [rollback]")
	}
	if err := pools.Initialize(ctx, settings.Zone.String()); err != nil {
		return err
	}
	identity := accounts.New(accountstore.Store{Pools: pools}, time.Now, rand.Reader)
	if err := identity.Bootstrap(ctx, settings.AdminEmail, settings.AdminPassword); err != nil {
		return err
	}
	api := rest.New(pools.Ready, time.Now)
	api.Accounts(identity)
	reservations := booking.New(bookingstore.Store{Pools: pools}, settings.Zone, time.Now)
	if err := reservations.Prune(ctx); err != nil {
		return err
	}
	api.Booking(reservations)
	return serve(settings.Addr, api)
}
