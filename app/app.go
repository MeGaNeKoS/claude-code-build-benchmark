package app

import (
	"context"
	"errors"
	"room-booking/infrastructure/config"
	"room-booking/infrastructure/database"
	"room-booking/server/rest"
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
	api := rest.New(pools.Ready, time.Now)
	return serve(settings.Addr, api)
}
