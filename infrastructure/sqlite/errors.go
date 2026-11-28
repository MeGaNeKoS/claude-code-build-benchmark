package sqlite

import (
	"errors"

	driver "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const primaryResultCodeMask = 0xff

func IsUniqueViolation(err error) bool {
	code, found := driverResultCode(err)
	return found && (code == sqlite3.SQLITE_CONSTRAINT_UNIQUE || code == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY)
}

func IsBusy(err error) bool {
	code, found := driverResultCode(err)
	if !found {
		return false
	}
	primary := code & primaryResultCodeMask
	return primary == sqlite3.SQLITE_BUSY || primary == sqlite3.SQLITE_LOCKED
}

func driverResultCode(err error) (int, bool) {
	var driverErr *driver.Error
	if !errors.As(err, &driverErr) {
		return 0, false
	}
	return driverErr.Code(), true
}
