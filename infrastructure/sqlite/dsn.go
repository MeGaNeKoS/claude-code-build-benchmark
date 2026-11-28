package sqlite

import (
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	driverName = "sqlite"

	busyTimeoutMillis  = 5000
	busyTimeoutKey     = "_busy_timeout"
	foreignKeysKey     = "_foreign_keys"
	foreignKeysOn      = "1"
	journalModeKey     = "_journal_mode"
	journalMode        = "WAL"
	transactionLockKey = "_txlock"
	transactionLock    = "immediate"

	uriScheme = "file"
)

func dataSourceName(path string) string {
	settings := url.Values{}
	settings.Set(busyTimeoutKey, strconv.Itoa(busyTimeoutMillis))
	settings.Set(foreignKeysKey, foreignKeysOn)
	settings.Set(journalModeKey, journalMode)
	settings.Set(transactionLockKey, transactionLock)
	database := url.URL{Scheme: uriScheme, Path: sqliteURIPath(path), RawQuery: settings.Encode()}
	return database.String()
}

func sqliteURIPath(path string) string {
	slashed := filepath.ToSlash(path)
	if strings.HasPrefix(slashed, "/") {
		return slashed
	}
	return "/" + slashed
}
