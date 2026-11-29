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
	ConfirmedBookingsBetween(ctx context.Context, room RoomID, start, end time.Time) ([]DayBooking, error)
	BookingsOfAccountStartingAfter(ctx context.Context, account accounts.AccountID, startsAfter time.Time) ([]Booking, error)
	WaitingEntriesOfAccountStartingAfter(ctx context.Context, account accounts.AccountID, startsAfter time.Time) ([]WaitlistEntry, error)
	ExpireWaitingStartedBy(ctx context.Context, startedBy, endedAt time.Time) (int64, error)
	RoomEverExisted(ctx context.Context, id RoomID) (bool, error)
	BookingsBetween(ctx context.Context, room *RoomID, start, end time.Time) ([]Booking, error)
	InWriteTx(ctx context.Context, work func(tx WriteTx) error) error
}

type AccountDirectory interface {
	EmailsOf(ctx context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error)
}

type WriteTx interface {
	FindRoom(ctx context.Context, id RoomID) (Room, error)
	HoldsBookingAt(ctx context.Context, account accounts.AccountID, slot SlotStart) (bool, error)
	CountConfirmed(ctx context.Context, room RoomID, slot SlotStart) (int, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
	FindBooking(ctx context.Context, id BookingID) (Booking, error)
	SaveCancellation(ctx context.Context, booking Booking) error
	SaveMove(ctx context.Context, booking Booking) error
	IsWaiting(ctx context.Context, account accounts.AccountID, room RoomID, slot SlotStart) (bool, error)
	InsertWaitlistEntry(ctx context.Context, entry NewWaitlistEntry) (WaitlistEntry, error)
	FirstWaitingEntry(ctx context.Context, room RoomID, slot SlotStart) (WaitlistEntry, bool, error)
	SaveWaitlistEnd(ctx context.Context, entry WaitlistEntry) error
	FutureSlotCounts(ctx context.Context, room RoomID, startsAfter time.Time) ([]SlotCount, error)
	FutureWaitingSlots(ctx context.Context, room RoomID, startsAfter time.Time) ([]SlotStart, error)
	UpdateRoom(ctx context.Context, room Room, nameKey string) error
	MarkRoomDeleted(ctx context.Context, room RoomID) error
}

type ServiceConfig struct {
	Store    Store
	Accounts AccountDirectory
	Now      func() time.Time
	Location *time.Location
}

type Service struct {
	store     Store
	directory AccountDirectory
	now       func() time.Time
	location  *time.Location
}

func NewService(config ServiceConfig) *Service {
	return &Service{store: config.Store, directory: config.Accounts, now: config.Now, location: config.Location}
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

func (s *Service) MyBookings(ctx context.Context, caller accounts.Caller) ([]Booking, error) {
	return s.store.BookingsOfAccountStartingAfter(ctx, caller.AccountID, s.now().Add(-slotLength))
}

func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date Date) (DayView, error) {
	room, err := s.store.FindRoom(ctx, roomID)
	if err != nil {
		return DayView{}, err
	}
	start, end := dayBounds(date, s.location)
	bookings, err := s.store.ConfirmedBookingsBetween(ctx, room.ID, start, end)
	if err != nil {
		return DayView{}, err
	}
	emails, err := s.bookerEmails(ctx, caller, bookings)
	if err != nil {
		return DayView{}, err
	}
	return buildDayView(room, date, slotsOfDay(date, room.Hours, s.location), bookings, emails), nil
}

func (s *Service) bookerEmails(ctx context.Context, caller accounts.Caller, bookings []DayBooking) (map[accounts.AccountID]accounts.Email, error) {
	if !caller.IsAdmin {
		return nil, nil
	}
	ids := make([]accounts.AccountID, 0, len(bookings))
	for _, booking := range bookings {
		ids = append(ids, booking.AccountID)
	}
	return s.directory.EmailsOf(ctx, ids)
}

func buildDayView(room Room, date Date, slots []SlotStart, bookings []DayBooking, emails map[accounts.AccountID]accounts.Email) DayView {
	counts := countBySlot(bookings)
	var bookers map[time.Time][]accounts.Email
	if emails != nil {
		bookers = bookersBySlot(bookings, emails)
	}
	daySlots := make([]DaySlot, 0, len(slots))
	for _, slot := range slots {
		daySlot := DaySlot{Slot: slot, Capacity: room.Capacity, SeatsTaken: counts[slot.Time()]}
		if emails != nil {
			daySlot.Bookers = bookersOf(bookers, slot)
		}
		daySlots = append(daySlots, daySlot)
	}
	return DayView{RoomID: room.ID, Date: date, Slots: daySlots}
}

func bookersOf(bookers map[time.Time][]accounts.Email, slot SlotStart) []accounts.Email {
	if found := bookers[slot.Time()]; found != nil {
		return found
	}
	return []accounts.Email{}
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

func (s *Service) Cancel(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error) {
	var cancelled Booking
	err := s.store.InWriteTx(ctx, func(tx WriteTx) error {
		var cancelErr error
		cancelled, cancelErr = s.cancelInTx(ctx, tx, caller.AccountID, id)
		return cancelErr
	})
	return cancelled, err
}

func (s *Service) cancelInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID) (Booking, error) {
	now := s.now()
	booking, err := s.ownedConfirmedBooking(ctx, tx, account, id)
	if err != nil {
		return Booking{}, err
	}
	if isSlotStarted(booking.Slot, now) {
		return Booking{}, ErrSlotStarted
	}
	cancelled, err := booking.cancelled(now)
	if err != nil {
		return Booking{}, err
	}
	if err = tx.SaveCancellation(ctx, cancelled); err != nil {
		return Booking{}, err
	}
	if err = s.promoteAfterFreeing(ctx, tx, cancelled.RoomID, cancelled.Slot, now); err != nil {
		return Booking{}, err
	}
	return cancelled, nil
}

func (s *Service) ownedConfirmedBooking(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID) (Booking, error) {
	booking, err := tx.FindBooking(ctx, id)
	if err != nil {
		return Booking{}, err
	}
	if booking.AccountID != account {
		return Booking{}, ErrBookingNotFound
	}
	if err = booking.requireConfirmed(); err != nil {
		return Booking{}, err
	}
	return booking, nil
}

func (s *Service) Reschedule(ctx context.Context, caller accounts.Caller, id BookingID, input BookingInput) (Booking, error) {
	var moved Booking
	err := s.store.InWriteTx(ctx, func(tx WriteTx) error {
		var rescheduleErr error
		moved, rescheduleErr = s.rescheduleInTx(ctx, tx, caller.AccountID, id, input)
		return rescheduleErr
	})
	return moved, err
}

func (s *Service) rescheduleInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, id BookingID, input BookingInput) (Booking, error) {
	now := s.now()
	booking, err := s.ownedConfirmedBooking(ctx, tx, account, id)
	if err != nil {
		return Booking{}, err
	}
	if isSlotStarted(booking.Slot, now) {
		return Booking{}, ErrSlotStarted
	}
	slot, err := parseSlotStart(input.SlotStart, s.location)
	if err != nil {
		return Booking{}, err
	}
	if err = checkSlotTiming(slot, now, s.location); err != nil {
		return Booking{}, err
	}
	room, err := tx.FindRoom(ctx, input.RoomID)
	if err != nil {
		return Booking{}, err
	}
	moved, err := booking.movedTo(room, slot)
	if err != nil {
		return Booking{}, err
	}
	if err = checkOpeningHours(room, slot, s.location); err != nil {
		return Booking{}, err
	}
	if !slot.equal(booking.Slot) {
		if err = s.checkAccountFreeAt(ctx, tx, account, slot); err != nil {
			return Booking{}, err
		}
	}
	if err = s.checkSeatFree(ctx, tx, room, slot); err != nil {
		return Booking{}, err
	}
	if err = tx.SaveMove(ctx, moved); err != nil {
		return Booking{}, err
	}
	if err = s.promoteAfterFreeing(ctx, tx, booking.RoomID, booking.Slot, now); err != nil {
		return Booking{}, err
	}
	return moved, nil
}

func (s *Service) promoteAfterFreeing(ctx context.Context, tx WriteTx, roomID RoomID, slot SlotStart, now time.Time) error {
	room, err := tx.FindRoom(ctx, roomID)
	if err != nil {
		return err
	}
	return s.promoteWaiters(ctx, tx, room, slot, now)
}

func (s *Service) checkAccountFreeAt(ctx context.Context, tx WriteTx, account accounts.AccountID, slot SlotStart) error {
	holds, err := tx.HoldsBookingAt(ctx, account, slot)
	if err != nil {
		return err
	}
	if holds {
		return ErrAlreadyBookedThatHour
	}
	return nil
}

func (s *Service) checkSeatFree(ctx context.Context, tx WriteTx, room Room, slot SlotStart) error {
	confirmed, err := tx.CountConfirmed(ctx, room.ID, slot)
	if err != nil {
		return err
	}
	if !hasFreeSeat(confirmed, room.Capacity) {
		return ErrSlotFull
	}
	return nil
}

func (s *Service) bookInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, roomID RoomID, slot SlotStart) (Booking, error) {
	room, err := tx.FindRoom(ctx, roomID)
	if err != nil {
		return Booking{}, err
	}
	if err = checkOpeningHours(room, slot, s.location); err != nil {
		return Booking{}, err
	}
	if err = s.checkAccountFreeAt(ctx, tx, account, slot); err != nil {
		return Booking{}, err
	}
	if err = s.checkSeatFree(ctx, tx, room, slot); err != nil {
		return Booking{}, err
	}
	booking, err := tx.InsertBooking(ctx, NewBooking{RoomID: room.ID, AccountID: account, Slot: slot, CreatedAt: s.now()})
	if err != nil {
		return Booking{}, err
	}
	booking.RoomName = room.Name
	return booking, nil
}
