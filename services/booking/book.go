package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

func (s *Service) Book(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (Booking, error) {
	now := s.now()
	booking := s.newBooking(caller.ID, roomID, start, now)
	decide := func(view SlotView) ([]WaitingEntry, error) {
		if err := checkBooking(view, start, now, s.location); err != nil {
			return nil, err
		}
		return dropEntries(view.HolderWaiting, now)
	}
	if err := s.store.Book(ctx, BookingWrite{Booking: booking, Decide: decide}); err != nil {
		return Booking{}, err
	}
	return booking, nil
}

func (s *Service) newBooking(account accounts.AccountID, room RoomID, start, now time.Time) Booking {
	return Booking{
		ID:        BookingID(s.newID()),
		Account:   account,
		RoomID:    room,
		Start:     start,
		State:     StateConfirmed,
		CreatedAt: now,
	}
}
