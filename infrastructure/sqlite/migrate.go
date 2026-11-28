package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"

	"github.com/pressly/goose/v3"
)

func applyMigrations(ctx context.Context, db *sql.DB, migrationFiles fs.FS) error {
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrationFiles)
	if errors.Is(err, goose.ErrNoMigrations) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
