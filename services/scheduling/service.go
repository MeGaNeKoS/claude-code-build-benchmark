package scheduling

import (
	"context"
	"time"

	accountsservice "roombooking/services/accounts"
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
	SlotOccupancy(ctx context.Context, room RoomID, slot SlotStart, caller accountsservice.AccountID) (SlotOccupancy, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
	ConfirmedBookingsBetween(ctx context.Context, room RoomID, from, to time.Time) ([]Booking, error)
	ConfirmedBookingsOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) ([]BookingWithRoom, error)
	FindBooking(ctx context.Context, id BookingID) (Booking, error)
	SaveCancellation(ctx context.Context, booking Booking) error
	MoveBooking(ctx context.Context, id BookingID, room RoomID, slot SlotStart) (Booking, error)
	InsertWaitlistEntry(ctx context.Context, entry NewWaitlistEntry) (WaitlistEntry, error)
	WaitingEntriesOfAccount(ctx context.Context, account accountsservice.AccountID, slotStartAfter time.Time) ([]WaitlistEntryWithRoom, error)
	EarliestWaitingEntry(ctx context.Context, room RoomID, slot SlotStart) (WaitlistEntry, bool, error)
	SaveWaitlistStatus(ctx context.Context, entry WaitlistEntry) error
	UnstartedConfirmedBookingsOfRoom(ctx context.Context, room RoomID, now time.Time) ([]Booking, error)
	WaitedSlotStartsOfRoom(ctx context.Context, room RoomID, now time.Time) ([]SlotStart, error)
	ReplaceRoom(ctx context.Context, id RoomID, spec RoomSpec) (Room, error)
	MarkRoomDeleted(ctx context.Context, id RoomID, deletedAt time.Time) error
	RoomExists(ctx context.Context, id RoomID) (bool, error)
	BookingsForExport(ctx context.Context, from, to time.Time, room *RoomID) ([]BookingWithRoom, error)
}

type AccountDirectory interface {
	EmailsByID(ctx context.Context, ids []accountsservice.AccountID) (map[accountsservice.AccountID]accountsservice.Email, error)
}

type Service struct {
	store     Store
	clock     Clock
	grid      Grid
	directory AccountDirectory
}

func NewService(store Store, clock Clock, grid Grid, directory AccountDirectory) *Service {
	return &Service{store: store, clock: clock, grid: grid, directory: directory}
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
