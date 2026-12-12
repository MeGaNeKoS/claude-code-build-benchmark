package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

type Store interface {
	Rooms(context.Context, *RoomID) ([]Room, error)
	Write(context.Context, func(Writer) error) error
}

type Writer interface {
	ActiveRoom(RoomID) (Room, error)
	CreateRoom(RoomSpec) (RoomID, error)
	ReplaceRoom(Room) error
	DeleteRoom(RoomID, time.Time) error
}

type Service struct {
	store Store
	zone  *time.Location
	now   func() time.Time
}

func New(store Store, zone *time.Location, now func() time.Time) *Service {
	return &Service{store: store, zone: zone, now: now}
}

func requireAdmin(actor accounts.Actor) error {
	if actor.Role != accounts.RoleAdmin {
		return ErrPermissionRequired
	}
	return nil
}
