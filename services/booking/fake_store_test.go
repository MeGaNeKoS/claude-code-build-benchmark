package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type fakeStore struct {
	rooms       []Room
	bookings    []Booking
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

func (f *fakeStore) Book(ctx context.Context, write BookingWrite) error {
	room, err := f.RoomByID(ctx, write.Booking.RoomID)
	if err != nil {
		return err
	}
	view := SlotView{
		Room:          room,
		Confirmed:     f.confirmedAt(room.ID, write.Booking.Start),
		HolderHasHour: f.holdsHour(write.Booking.Account, write.Booking.Start),
	}
	if err := write.Decide(view); err != nil {
		return err
	}
	f.bookings = append(f.bookings, write.Booking)
	return nil
}

func (f *fakeStore) confirmedAt(room RoomID, start time.Time) int {
	count := 0
	for _, booking := range f.bookings {
		if booking.State == StateConfirmed && booking.RoomID == room && booking.Start.Equal(start) {
			count++
		}
	}
	return count
}

func (f *fakeStore) holdsHour(account accounts.AccountID, start time.Time) bool {
	for _, booking := range f.bookings {
		if booking.State == StateConfirmed && booking.Account == account && booking.Start.Equal(start) {
			return true
		}
	}
	return false
}
