package booking

import "context"

type BookingWrite struct {
	Booking Booking
	Decide  func(view SlotView) error
}

type Store interface {
	CreateRoom(ctx context.Context, room Room) error
	Rooms(ctx context.Context) ([]Room, error)
	RoomByID(ctx context.Context, id RoomID) (Room, error)
	Book(ctx context.Context, write BookingWrite) error
}
