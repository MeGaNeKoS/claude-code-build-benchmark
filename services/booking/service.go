package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type NewRoom struct {
	Input     RoomInput
	NameKey   string
	CreatedAt time.Time
}

type Store interface {
	CreateRoom(ctx context.Context, room NewRoom) (Room, error)
	ListLiveRooms(ctx context.Context) ([]Room, error)
	FindLiveRoom(ctx context.Context, id RoomID) (Room, error)
	Atomically(ctx context.Context, work func(Tx) error) error
	ListOwnConfirmedEndingAfter(ctx context.Context, user accounts.UserID, endsAfter time.Time) ([]OwnBooking, error)
}

type Tx interface {
	FindLiveRoom(ctx context.Context, id RoomID) (Room, error)
	HoldsConfirmedAt(ctx context.Context, user accounts.UserID, slot Slot) (bool, error)
	CountConfirmed(ctx context.Context, room RoomID, slot Slot) (int, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
}

type Service struct {
	store    Store
	clock    func() time.Time
	location *time.Location
}

func NewService(store Store, clock func() time.Time, location *time.Location) *Service {
	return &Service{store: store, clock: clock, location: location}
}
