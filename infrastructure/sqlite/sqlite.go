package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strconv"

	_ "modernc.org/sqlite"
)

const (
	driverName        = "sqlite"
	busyTimeoutMillis = 5000
)

func Open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open(driverName, connectionString(path))
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := migrate(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func connectionString(path string) string {
	pragmas := []string{
		"busy_timeout(" + strconv.Itoa(busyTimeoutMillis) + ")",
		"foreign_keys(1)",
		"journal_mode(WAL)",
		"synchronous(NORMAL)",
	}
	query := url.Values{}
	for _, pragma := range pragmas {
		query.Add("_pragma", pragma)
	}
	query.Set("_txlock", "immediate")
	databaseURL := url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: query.Encode()}
	return databaseURL.String()
}
