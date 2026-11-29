package booking

import (
	"context"
	"time"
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
}

type Service struct {
	store Store
	clock func() time.Time
}

func NewService(store Store, clock func() time.Time) *Service {
	return &Service{store: store, clock: clock}
}
