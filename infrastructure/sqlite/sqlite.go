package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/pressly/goose/v3"
	"modernc.org/sqlite"

	"roombooking/migrations"
)

const (
	driverName             = "sqlite"
	busyTimeoutMillis      = 5000
	immediateTransaction   = "immediate"
	sqliteConstraintUnique = 2067
)

func IsUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqliteConstraintUnique
}

func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, connectionString(path))
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping database %s: %w", path, err), db.Close())
	}
	return db, nil
}

func connectionString(path string) string {
	settings := url.Values{}
	settings.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", busyTimeoutMillis))
	settings.Add("_pragma", "journal_mode(WAL)")
	settings.Add("_pragma", "foreign_keys(1)")
	settings.Set("_txlock", immediateTransaction)
	return path + "?" + settings.Encode()
}

func Migrate(ctx context.Context, db *sql.DB) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
