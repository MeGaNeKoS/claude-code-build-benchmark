package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	driver "modernc.org/sqlite"
)

const (
	busyTimeout           = time.Second
	maxConnections        = 8
	sqliteBusy            = 5
	sqliteLocked          = 6
	sqlitePrimaryCodeMask = 0xff
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func IsBusy(err error) bool {
	var failure *driver.Error
	if !errors.As(err, &failure) {
		return false
	}
	switch failure.Code() & sqlitePrimaryCodeMask {
	case sqliteBusy, sqliteLocked:
		return true
	default:
		return false
	}
}

func Open(ctx context.Context, path, zone string) (*sql.DB, error) {
	dsn, err := connectionURL(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(maxConnections)
	if err := migrate(ctx, db); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if err := pinZone(ctx, db, zone); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

func connectionURL(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve database path: %w", err)
	}
	urlPath := filepath.ToSlash(absolutePath)
	if !strings.HasPrefix(urlPath, "/") {
		urlPath = "/" + urlPath
	}
	parameters := url.Values{"mode": {"rwc"}, "_txlock": {"immediate"}}
	parameters.Add("_pragma", "busy_timeout("+strconv.FormatInt(busyTimeout.Milliseconds(), 10)+")")
	parameters.Add("_pragma", "foreign_keys(1)")
	parameters.Add("_pragma", "journal_mode(WAL)")
	dsn := url.URL{Scheme: "file", Path: urlPath, RawQuery: parameters.Encode()}
	return dsn.String(), nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	source, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("load embedded migrations: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, source)
	if err != nil {
		return fmt.Errorf("configure migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply database migrations: %w", err)
	}
	return nil
}

func pinZone(ctx context.Context, db *sql.DB, zone string) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin time zone setup: %w", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	if _, err := tx.ExecContext(ctx, "INSERT INTO settings (id, time_zone) VALUES (1, ?) ON CONFLICT(id) DO NOTHING", zone); err != nil {
		return fmt.Errorf("store time zone: %w", err)
	}
	var storedZone string
	if err := tx.QueryRowContext(ctx, "SELECT time_zone FROM settings WHERE id = 1").Scan(&storedZone); err != nil {
		return fmt.Errorf("read stored time zone: %w", err)
	}
	if storedZone != zone {
		return errors.New("ROOM_BOOKING_ZONE differs from the time zone stored in the database")
	}
	return tx.Commit()
}
