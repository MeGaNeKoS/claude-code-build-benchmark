package booking

import (
	"context"
	"slices"
	"time"

	"roombooking/services/accounts"
)

type fakeStore struct {
	rooms           []Room
	deletedRooms    []Room
	bookings        []Booking
	createErr       error
	createCalls     int
	bookingsOfCalls int
	replaces        []RoomReplace
	deletes         []RoomDelete
	entries         []WaitingEntry
	entriesOfCalls  int
	exportPages     []ExportPage
	exportPageErr   error
	exportErrCall   int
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
		HolderHasHour: f.holdsHour(write.Booking.Account, write.Booking.Start, write.Booking.ID),
		HolderWaiting: f.waitingOfHolderAt(write.Booking.Account, write.Booking.Start),
	}
	dropped, err := write.Decide(view)
	if err != nil {
		return err
	}
	if err := f.endEntries(dropped); err != nil {
		return err
	}
	f.bookings = append(f.bookings, write.Booking)
	return nil
}

func (f *fakeStore) ConfirmedBookingsInRoom(_ context.Context, roomID RoomID, from, to time.Time) ([]Booking, error) {
	var found []Booking
	for _, booking := range f.bookings {
		if booking.RoomID == roomID && booking.State == StateConfirmed && inWindow(booking.Start, from, to) {
			found = append(found, booking)
		}
	}
	slices.SortStableFunc(found, byStartThenCreation)
	return found, nil
}

func (f *fakeStore) BookingsOf(_ context.Context, account accounts.AccountID, from, to time.Time) ([]BookingListing, error) {
	f.bookingsOfCalls++
	var found []BookingListing
	for _, booking := range f.bookings {
		if booking.Account == account && inWindow(booking.Start, from, to) {
			found = append(found, BookingListing{Booking: booking, RoomName: f.roomName(booking.RoomID)})
		}
	}
	slices.SortStableFunc(found, func(a, b BookingListing) int {
		return a.Booking.Start.Compare(b.Booking.Start)
	})
	return found, nil
}

func (f *fakeStore) roomName(id RoomID) string {
	for _, room := range slices.Concat(f.rooms, f.deletedRooms) {
		if room.ID == id {
			return room.Name
		}
	}
	return ""
}

func (f *fakeStore) CancelBooking(ctx context.Context, cancel BookingCancel) (Booking, error) {
	index, err := f.indexOf(cancel.ID)
	if err != nil {
		return Booking{}, err
	}
	current := f.bookings[index]
	room, err := f.RoomByID(ctx, current.RoomID)
	if err != nil {
		return Booking{}, err
	}
	outcome, err := cancel.Decide(CancelView{Current: current, Vacated: f.slotQueue(room, current.Start, current.ID)})
	if err != nil {
		return Booking{}, err
	}
	if err := f.applyPromotion(outcome.Promotion); err != nil {
		return Booking{}, err
	}
	f.bookings[index] = outcome.Booking
	return outcome.Booking, nil
}

func (f *fakeStore) RescheduleBooking(ctx context.Context, move BookingMove) (Booking, error) {
	index, err := f.indexOf(move.ID)
	if err != nil {
		return Booking{}, err
	}
	view := MoveView{Current: f.bookings[index]}
	vacatedRoom, err := f.RoomByID(ctx, view.Current.RoomID)
	if err != nil {
		return Booking{}, err
	}
	view.Vacated = f.slotQueue(vacatedRoom, view.Current.Start, view.Current.ID)
	if room, err := f.RoomByID(ctx, move.RoomID); err == nil {
		view.Target = &SlotView{
			Room:          room,
			Confirmed:     f.confirmedAt(room.ID, move.Start),
			HolderHasHour: f.holdsHour(view.Current.Account, move.Start, move.ID),
			HolderWaiting: f.waitingOfHolderAt(view.Current.Account, move.Start),
		}
	}
	outcome, err := move.Decide(view)
	if err != nil {
		return Booking{}, err
	}
	if err := f.endEntries(outcome.Dropped); err != nil {
		return Booking{}, err
	}
	if err := f.applyPromotion(outcome.Promotion); err != nil {
		return Booking{}, err
	}
	f.bookings[index] = outcome.Booking
	return outcome.Booking, nil
}

func (f *fakeStore) indexOf(id BookingID) (int, error) {
	for index, booking := range f.bookings {
		if booking.ID == id {
			return index, nil
		}
	}
	return 0, ErrBookingNotFound
}

func inWindow(instant, from, to time.Time) bool {
	return !instant.Before(from) && instant.Before(to)
}

func byStartThenCreation(a, b Booking) int {
	if order := a.Start.Compare(b.Start); order != 0 {
		return order
	}
	return a.CreatedAt.Compare(b.CreatedAt)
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

func (f *fakeStore) holdsHour(account accounts.AccountID, start time.Time, except BookingID) bool {
	for _, booking := range f.bookings {
		if booking.ID != except && booking.State == StateConfirmed && booking.Account == account && booking.Start.Equal(start) {
			return true
		}
	}
	return false
}
