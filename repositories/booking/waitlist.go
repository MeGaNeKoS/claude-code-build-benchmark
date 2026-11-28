package booking

import (
	"context"
	"errors"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

var ErrWaitlistNotBuilt = errors.New("bookingrepo: waitlist is not built")

func (s *Store) JoinWaitlist(ctx context.Context, join booking.EntryJoin) error {
	return ErrWaitlistNotBuilt
}

func (s *Store) WithdrawEntry(ctx context.Context, withdraw booking.EntryWithdraw) (booking.WaitingEntry, error) {
	return booking.WaitingEntry{}, ErrWaitlistNotBuilt
}

func (s *Store) EntriesOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]booking.EntryListing, error) {
	return nil, ErrWaitlistNotBuilt
}
