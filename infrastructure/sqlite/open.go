package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"

	"roombooking/migrations"

	_ "modernc.org/sqlite"
)

func Open(ctx context.Context, path string) (*sql.DB, error) {
	return openMigrated(ctx, path, migrations.Files)
}

func openMigrated(ctx context.Context, path string, migrationFiles fs.FS) (*sql.DB, error) {
	db, err := openConnections(ctx, path)
	if err != nil {
		return nil, err
	}
	if err := applyMigrations(ctx, db, migrationFiles); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func openConnections(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, dataSourceName(path))
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}
