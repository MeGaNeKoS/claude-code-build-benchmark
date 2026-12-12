package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	readers     = 4
	busyTimeout = 5 * time.Second
)

type Pools struct {
	Writer, Reader *sql.DB
}

func Open(ctx context.Context, path string) (*Pools, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	writer, err := pool(path, 1)
	if err != nil {
		return nil, err
	}
	reader, err := pool(path, readers)
	if err != nil {
		return nil, errors.Join(err, writer.Close())
	}
	p := &Pools{Writer: writer, Reader: reader}
	for _, db := range []*sql.DB{writer, reader} {
		if err := checkPragmas(ctx, db); err != nil {
			return nil, errors.Join(err, p.Close())
		}
	}
	return p, nil
}

func pool(path string, size int) (*sql.DB, error) {
	options := url.Values{}
	options.Set("_foreign_keys", "on")
	options.Set("_busy_timeout", fmt.Sprint(busyTimeout.Milliseconds()))
	options.Set("_synchronous", "FULL")
	if size == 1 {
		options.Set("_journal_mode", "WAL")
		options.Set("_txlock", "immediate")
	} else {
		options.Set("_query_only", "on")
	}
	uri := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(path), "/"), RawQuery: options.Encode()}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(size)
	db.SetMaxIdleConns(size)
	return db, nil
}

func checkPragmas(ctx context.Context, db *sql.DB) error {
	var journal string
	var synchronous, keys, timeout int
	row := db.QueryRowContext(ctx, `SELECT journal_mode,synchronous,foreign_keys,timeout FROM pragma_journal_mode,pragma_synchronous,pragma_foreign_keys,pragma_busy_timeout`)
	if err := row.Scan(&journal, &synchronous, &keys, &timeout); err != nil {
		return err
	}
	if journal != "wal" || synchronous != 2 || keys != 1 || timeout != int(busyTimeout.Milliseconds()) {
		return errors.New("unexpected SQLite settings")
	}
	slog.Info("sqlite connected", "connections", db.Stats().MaxOpenConnections, "journal", journal, "synchronous", synchronous, "foreign_keys", keys, "busy_ms", timeout)
	return nil
}

func (p *Pools) Close() error { return errors.Join(p.Reader.Close(), p.Writer.Close()) }

func (p *Pools) Ready(ctx context.Context) error {
	var zone string
	return p.Reader.QueryRowContext(ctx, "SELECT zone FROM settings WHERE id=1").Scan(&zone)
}

func (p *Pools) Write(ctx context.Context, work func(*sql.Tx) error) (err error) {
	tx, err := p.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if rollback := tx.Rollback(); rollback != nil && !errors.Is(rollback, sql.ErrTxDone) {
			err = errors.Join(err, rollback)
		}
	}()
	if err = work(tx); err != nil {
		return err
	}
	return tx.Commit()
}
