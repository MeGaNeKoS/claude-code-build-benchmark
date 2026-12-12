package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/pressly/goose/v3"
	"room-booking/migrations"
)

func (p *Pools) Initialize(ctx context.Context, zone string) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, p.Writer, migrations.Files)
	if err != nil {
		return err
	}
	current, target, err := provider.GetVersions(ctx)
	if err != nil {
		return err
	}
	if current > target {
		return fmt.Errorf("database version %d exceeds supported version %d", current, target)
	}
	if _, err = provider.Up(ctx); err != nil {
		return err
	}
	slog.Info("schema ready", "version", target)
	return p.Write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO settings(id,zone) VALUES(1,?) ON CONFLICT(id) DO NOTHING", zone); err != nil {
			return err
		}
		var existing string
		if err := tx.QueryRowContext(ctx, "SELECT zone FROM settings WHERE id=1").Scan(&existing); err != nil {
			return err
		}
		if existing != zone {
			return fmt.Errorf("TIME_ZONE must match database zone %q", existing)
		}
		return nil
	})
}

func (p *Pools) Rollback(ctx context.Context) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, p.Writer, migrations.Files)
	if err != nil {
		return err
	}
	_, err = provider.Down(ctx)
	return err
}
