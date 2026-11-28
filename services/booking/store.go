package booking

import "context"

type Store interface {
	CreateRoom(ctx context.Context, room Room) error
	Rooms(ctx context.Context) ([]Room, error)
	RoomByID(ctx context.Context, id RoomID) (Room, error)
}
