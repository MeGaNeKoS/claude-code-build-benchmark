package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

type Store interface {
	Rooms(context.Context, *RoomID) ([]Room, error)
	DaySnapshot(context.Context, DayWindow) (DaySnapshot, error)
	OwnBookings(context.Context, accounts.ID) ([]Booking, error)
	OwnWaitlist(context.Context, accounts.ID, time.Time) ([]WaitEntry, error)
	StreamExport(context.Context, ExportWindow, func(ExportBooking) error) error
	Write(context.Context, func(Writer) error) error
}

type Writer interface {
	ActiveRoom(RoomID) (Room, error)
	CreateRoom(RoomSpec) (RoomID, error)
	ReplaceRoom(Room) error
	DeleteRoom(RoomID, time.Time) error
	FutureOccupancy(RoomID, time.Time) ([]OccupiedSlot, error)
	HoldsBooking(accounts.ID, time.Time, BookingID) (bool, error)
	Occupancy(SlotRequest) (int64, error)
	CreateBooking(Booking) (BookingID, error)
	Booking(BookingID) (Booking, error)
	CancelBooking(BookingID, time.Time) error
	MoveBooking(BookingID, SlotRequest) error
	DiscardExpiredWaitlist(time.Time) error
	AddWaitEntry(WaitEntry) (WaitlistID, error)
	WaitEntry(WaitlistID) (WaitEntry, error)
	RemoveWaitEntry(WaitlistID) error
	SlotWaitlist(SlotRequest) ([]WaitEntry, error)
	WaitingStarts(RoomID) ([]time.Time, error)
	RemoveSlotWaitlist(SlotRequest) error
	RemoveRoomWaitlist(RoomID) error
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
