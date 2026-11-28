package booking

import (
	"database/sql"
	"fmt"

	"roombooking/infrastructure/sqlite"
	"roombooking/services/booking"
)

var _ booking.Store = (*Store)(nil)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func storeError(err error) error {
	switch {
	case err == nil:
		return nil
	case sqlite.IsUniqueViolation(err):
		return booking.ErrRoomNameTaken
	case sqlite.IsBusy(err):
		return booking.ErrStorageBusy
	default:
		return fmt.Errorf("bookingrepo: %w", err)
	}
}
