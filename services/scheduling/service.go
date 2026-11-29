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
	InWriteTx(ctx context.Context, work func(tx WriteTx) error) error
}

type WriteTx interface {
	FindRoom(ctx context.Context, id RoomID) (Room, error)
	HoldsBookingAt(ctx context.Context, account accounts.AccountID, slot SlotStart) (bool, error)
	CountConfirmed(ctx context.Context, room RoomID, slot SlotStart) (int, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
}

type ServiceConfig struct {
	Store    Store
	Now      func() time.Time
	Location *time.Location
}

type Service struct {
	store    Store
	now      func() time.Time
	location *time.Location
}

func NewService(config ServiceConfig) *Service {
	return &Service{store: config.Store, now: config.Now, location: config.Location}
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

func (s *Service) Book(ctx context.Context, caller accounts.Caller, input BookingInput) (Booking, error) {
	slot, err := parseSlotStart(input.SlotStart, s.location)
	if err != nil {
		return Booking{}, err
	}
	if err = checkSlotTiming(slot, s.now(), s.location); err != nil {
		return Booking{}, err
	}
	var booking Booking
	err = s.store.InWriteTx(ctx, func(tx WriteTx) error {
		var bookErr error
		booking, bookErr = s.bookInTx(ctx, tx, caller.AccountID, input.RoomID, slot)
		return bookErr
	})
	return booking, err
}

func (s *Service) bookInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, roomID RoomID, slot SlotStart) (Booking, error) {
	room, err := tx.FindRoom(ctx, roomID)
	if err != nil {
		return Booking{}, err
	}
	if !isWithinOpeningHours(room.Hours, slot, s.location) {
		return Booking{}, ErrOutsideOpeningHours
	}
	holds, err := tx.HoldsBookingAt(ctx, account, slot)
	if err != nil {
		return Booking{}, err
	}
	if holds {
		return Booking{}, ErrAlreadyBookedThatHour
	}
	confirmed, err := tx.CountConfirmed(ctx, room.ID, slot)
	if err != nil {
		return Booking{}, err
	}
	if !hasFreeSeat(confirmed, room.Capacity) {
		return Booking{}, ErrSlotFull
	}
	booking, err := tx.InsertBooking(ctx, NewBooking{RoomID: room.ID, AccountID: account, Slot: slot, CreatedAt: s.now()})
	if err != nil {
		return Booking{}, err
	}
	booking.RoomName = room.Name
	return booking, nil
}
