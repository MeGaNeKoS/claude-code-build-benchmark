package scheduling

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
}

type Store interface {
	InTransaction(ctx context.Context, fn func(tx Tx) error) error
}

type Tx interface {
	InsertRoom(ctx context.Context, spec RoomSpec, createdAt time.Time) (Room, error)
	ListActiveRooms(ctx context.Context) ([]Room, error)
	FindActiveRoom(ctx context.Context, id RoomID) (Room, error)
}

type Service struct {
	store Store
	clock Clock
}

func NewService(store Store, clock Clock) *Service {
	return &Service{store: store, clock: clock}
}

func (s *Service) CreateRoom(ctx context.Context, request RoomSpecRequest) (Room, error) {
	spec, err := NewRoomSpec(request)
	if err != nil {
		return Room{}, err
	}
	var room Room
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		inserted, err := tx.InsertRoom(ctx, spec, s.clock.Now())
		if err != nil {
			return err
		}
		room = inserted
		return nil
	})
	if err != nil {
		return Room{}, err
	}
	return room, nil
}

func (s *Service) ListRooms(ctx context.Context) ([]Room, error) {
	var rooms []Room
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		listed, err := tx.ListActiveRooms(ctx)
		if err != nil {
			return err
		}
		rooms = listed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rooms, nil
}

func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error) {
	var room Room
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		found, err := tx.FindActiveRoom(ctx, id)
		if err != nil {
			return err
		}
		room = found
		return nil
	})
	if err != nil {
		return Room{}, err
	}
	return room, nil
}
