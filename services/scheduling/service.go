package scheduling

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type Store interface {
	CreateRoom(ctx context.Context, room NewRoom) (Room, error)
	ListRooms(ctx context.Context) ([]Room, error)
	FindRoom(ctx context.Context, id RoomID) (Room, error)
}

type ServiceConfig struct {
	Store Store
	Now   func() time.Time
}

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(config ServiceConfig) *Service {
	return &Service{store: config.Store, now: config.Now}
}

func requireAdmin(caller accounts.Caller) error {
	if !caller.IsAdmin {
		return ErrForbidden
	}
	return nil
}

func (s *Service) CreateRoom(ctx context.Context, caller accounts.Caller, input RoomInput) (Room, error) {
	name, capacity, hours, err := parseRoom(input)
	if err != nil {
		return Room{}, err
	}
	if err := requireAdmin(caller); err != nil {
		return Room{}, err
	}
	return s.store.CreateRoom(ctx, NewRoom{Name: name, NameKey: roomNameKey(name), Capacity: capacity, Hours: hours, CreatedAt: s.now()})
}

func (s *Service) ListRooms(ctx context.Context) ([]Room, error) {
	return s.store.ListRooms(ctx)
}

func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error) {
	return s.store.FindRoom(ctx, id)
}
