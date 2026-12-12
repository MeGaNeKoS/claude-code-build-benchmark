package booking

import (
	"context"
	"time"
)

type Store interface {
	View(context.Context, func(Reader) error) error
	Change(context.Context, func(Writer) error) error
}

type Reader interface {
	Export(Selection, func(ExportRow) error) error
	Waits(Page, time.Time) ([]Entry, error)
	Future(int64, time.Time) ([]Count, error)
	Personal(Page) ([]Reservation, error)
	Owned(Ownership) (Reservation, error)
	Holds(Request, int64) (bool, error)
	Occupants(Slot) ([]string, error)
	Taken(Slot) (int, error)
	Rooms() ([]Room, error)
	Room(int64) (Room, error)
}

type Writer interface {
	Queue
	Update(Reservation) error
	Insert(Reservation) (int64, error)
	Reader
	SaveRoom(Room) (int64, error)
	Retire(int64, time.Time) error
}

type Service struct {
	store Store
	zone  *time.Location
	now   func() time.Time
}

func New(store Store, zone *time.Location, now func() time.Time) *Service {
	return &Service{store: store, zone: zone, now: now}
}

type Refusal struct{ Field, Code, Detail string }

func (r *Refusal) Error() string { return r.Detail }

func conflict(code, detail string) *Refusal { return &Refusal{Code: code, Detail: detail} }
func invalid(field, code, detail string) *Refusal {
	return &Refusal{Field: field, Code: code, Detail: detail}
}

var (
	ErrNotFound = conflict("not_found", "No such record.")
	ErrRoomName = conflict("duplicate_room", "That room name is already in use.")
)
