package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"

	"roombooking/migrations"
)

const (
	driverName              = "sqlite"
	busyTimeoutMilliseconds = 5000
	maxOpenConnections      = 1
)

var connectionPragmas = []string{
	"journal_mode(WAL)",
	"foreign_keys(1)",
	fmt.Sprintf("busy_timeout(%d)", busyTimeoutMilliseconds),
}

func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := openDatabase(path)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, closeAfter(db, fmt.Errorf("ping database: %w", err))
	}
	if err := applyMigrations(ctx, db); err != nil {
		return nil, closeAfter(db, err)
	}
	return db, nil
}

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, dataSourceName(path))
	if err != nil {
		return nil, fmt.Errorf("open database handle: %w", err)
	}
	db.SetMaxOpenConns(maxOpenConnections)
	return db, nil
}

func dataSourceName(path string) string {
	pragmas := url.Values{}
	for _, pragma := range connectionPragmas {
		pragmas.Add("_pragma", pragma)
	}
	return path + "?" + pragmas.Encode()
}

func applyMigrations(ctx context.Context, db *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

func closeAfter(db *sql.DB, cause error) error {
	return errors.Join(cause, db.Close())
}
