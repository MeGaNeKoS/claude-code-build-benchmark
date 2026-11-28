package booking

import (
	"context"
)

type fakeStore struct {
	rooms       []Room
	createErr   error
	createCalls int
}

func (f *fakeStore) CreateRoom(_ context.Context, room Room) error {
	f.createCalls++
	if f.createErr != nil {
		return f.createErr
	}
	f.rooms = append(f.rooms, room)
	return nil
}

func (f *fakeStore) Rooms(_ context.Context) ([]Room, error) {
	return f.rooms, nil
}

func (f *fakeStore) RoomByID(_ context.Context, id RoomID) (Room, error) {
	for _, room := range f.rooms {
		if room.ID == id {
			return room, nil
		}
	}
	return Room{}, ErrRoomNotFound
}
