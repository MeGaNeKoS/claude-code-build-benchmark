package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type NewRoom struct {
	Input     RoomInput
	NameKey   string
	CreatedAt time.Time
}

type Store interface {
	CreateRoom(ctx context.Context, room NewRoom) (Room, error)
	ListLiveRooms(ctx context.Context) ([]Room, error)
	FindLiveRoom(ctx context.Context, id RoomID) (Room, error)
	Atomically(ctx context.Context, work func(Tx) error) error
	ListOwnConfirmedEndingAfter(ctx context.Context, user accounts.UserID, endsAfter time.Time) ([]OwnBooking, error)
	SlotOccupancy(ctx context.Context, room RoomID, from, to time.Time) (map[int64][]accounts.UserID, error)
	ListOwnWaitlistStartingAfter(ctx context.Context, user accounts.UserID, after time.Time) ([]OwnWaitlistEntry, error)
	CheckRoomExists(ctx context.Context, id RoomID) error
	EachBookingForExport(ctx context.Context, window ExportWindow, each func([]ExportRow) error) error
}

type EmailDirectory interface {
	EmailsOf(ctx context.Context, ids []accounts.UserID) (map[accounts.UserID]accounts.Email, error)
}

type Tx interface {
	FindLiveRoom(ctx context.Context, id RoomID) (Room, error)
	HoldsConfirmedAtExcept(ctx context.Context, hold ConfirmedHold) (bool, error)
	CountConfirmed(ctx context.Context, room RoomID, slot Slot) (int, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
	FindBooking(ctx context.Context, id BookingID) (Booking, error)
	WriteStatus(ctx context.Context, change StatusChange) (Booking, error)
	MoveBooking(ctx context.Context, move BookingMove) (Booking, error)
	FutureConfirmedCounts(ctx context.Context, room RoomID, after time.Time) (map[int64]int, error)
	UpdateRoom(ctx context.Context, update RoomUpdate) (Room, error)
	HasFutureConfirmed(ctx context.Context, room RoomID, after time.Time) (bool, error)
	MarkRoomDeleted(ctx context.Context, room RoomID, at time.Time) error
	InsertWaitlistEntry(ctx context.Context, entry WaitlistEntry) error
	FirstWaiter(ctx context.Context, room RoomID, slot Slot) (WaitlistEntry, bool, error)
	DeleteWaitlistEntry(ctx context.Context, entry WaitlistEntry) error
	SlotsWithWaiters(ctx context.Context, room RoomID, after time.Time) ([]Slot, error)
}

type Service struct {
	store    Store
	clock    func() time.Time
	location *time.Location
	emails   EmailDirectory
}

type Dependencies struct {
	Store    Store
	Clock    func() time.Time
	Location *time.Location
	Emails   EmailDirectory
}

func NewService(deps Dependencies) *Service {
	return &Service{store: deps.Store, clock: deps.Clock, location: deps.Location, emails: deps.Emails}
}
