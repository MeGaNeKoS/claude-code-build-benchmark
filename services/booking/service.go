package booking

import (
	"context"
	"time"
)

type Deps struct {
	Store    Store
	Now      func() time.Time
	NewID    func() string
	Location *time.Location
	Emails   EmailDirectory
}

type Service struct {
	store    Store
	now      func() time.Time
	newID    func() string
	location *time.Location
	emails   EmailDirectory
}

func NewService(deps Deps) *Service {
	return &Service{store: deps.Store, now: deps.Now, newID: deps.NewID, location: deps.Location, emails: deps.Emails}
}

func (s *Service) CreateRoom(ctx context.Context, input RoomInput) (Room, error) {
	checked, err := checkRoom(input)
	if err != nil {
		return Room{}, err
	}
	room := s.newRoom(checked)
	if err := s.store.CreateRoom(ctx, room); err != nil {
		return Room{}, err
	}
	return room, nil
}

func (s *Service) Rooms(ctx context.Context) ([]Room, error) {
	return s.store.Rooms(ctx)
}

func (s *Service) Room(ctx context.Context, id RoomID) (Room, error) {
	return s.store.RoomByID(ctx, id)
}

func (s *Service) newRoom(input RoomInput) Room {
	return Room{
		ID:        RoomID(s.newID()),
		Name:      input.Name,
		Capacity:  input.Capacity,
		Hours:     input.Hours,
		CreatedAt: s.now(),
	}
}
