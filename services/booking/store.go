package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type BookingWrite struct {
	Booking Booking
	Decide  func(view SlotView) ([]WaitingEntry, error)
}

type EmailDirectory interface {
	EmailsByID(ctx context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error)
}

type Store interface {
	CreateRoom(ctx context.Context, room Room) error
	Rooms(ctx context.Context) ([]Room, error)
	RoomByID(ctx context.Context, id RoomID) (Room, error)
	Book(ctx context.Context, write BookingWrite) error
	ConfirmedBookingsInRoom(ctx context.Context, roomID RoomID, from, to time.Time) ([]Booking, error)
	BookingsOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]BookingListing, error)
	ReplaceRoom(ctx context.Context, replace RoomReplace) (RoomReplaceOutcome, error)
	DeleteRoom(ctx context.Context, del RoomDelete) error
	CancelBooking(ctx context.Context, cancel BookingCancel) (Booking, error)
	RescheduleBooking(ctx context.Context, move BookingMove) (Booking, error)
	JoinWaitlist(ctx context.Context, join EntryJoin) error
	WithdrawEntry(ctx context.Context, withdraw EntryWithdraw) (WaitingEntry, error)
	EntriesOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]EntryListing, error)
	ExpireEntries(ctx context.Context, expiry EntryExpiry) error
	RoomInHistory(ctx context.Context, id RoomID) (Room, error)
	ExportPage(ctx context.Context, page ExportPage) ([]BookingListing, error)
}
