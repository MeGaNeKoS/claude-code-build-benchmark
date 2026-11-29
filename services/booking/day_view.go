package booking

import (
	"context"
	"fmt"
	"slices"

	"roombooking/services/accounts"
)

type DaySlot struct {
	Slot     Slot
	Capacity int
	Taken    int
	BookedBy []string
}

type DayView struct {
	RoomID RoomID
	Date   LocalDate
	Slots  []DaySlot
}

func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date LocalDate) (DayView, error) {
	room, err := s.store.FindLiveRoom(ctx, roomID)
	if err != nil {
		return DayView{}, err
	}
	slots := daySlots(date, room.Hours, s.location)
	bookers, err := s.slotBookers(ctx, roomID, slots)
	if err != nil {
		return DayView{}, err
	}
	view := DayView{RoomID: roomID, Date: date, Slots: make([]DaySlot, 0, len(slots))}
	for _, slot := range slots {
		view.Slots = append(view.Slots, DaySlot{Slot: slot, Capacity: room.Capacity, Taken: len(bookers[slot.UnixStart()])})
	}
	if caller.Role != accounts.RoleAdmin {
		return view, nil
	}
	if err := s.fillBookedBy(ctx, view.Slots, bookers); err != nil {
		return DayView{}, err
	}
	return view, nil
}

func (s *Service) slotBookers(ctx context.Context, roomID RoomID, slots []Slot) (map[int64][]accounts.UserID, error) {
	if len(slots) == 0 {
		return map[int64][]accounts.UserID{}, nil
	}
	return s.store.SlotOccupancy(ctx, roomID, slots[0].Start(), slots[len(slots)-1].End())
}

func (s *Service) fillBookedBy(ctx context.Context, slots []DaySlot, bookers map[int64][]accounts.UserID) error {
	emails, err := s.emails.EmailsOf(ctx, distinctBookers(bookers))
	if err != nil {
		return err
	}
	for index := range slots {
		names, err := bookerEmails(bookers[slots[index].Slot.UnixStart()], emails)
		if err != nil {
			return err
		}
		slots[index].BookedBy = names
	}
	return nil
}

func distinctBookers(bookers map[int64][]accounts.UserID) []accounts.UserID {
	seen := make(map[accounts.UserID]bool)
	var ids []accounts.UserID
	for _, slotBookers := range bookers {
		for _, id := range slotBookers {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func bookerEmails(ids []accounts.UserID, emails map[accounts.UserID]accounts.Email) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		email, found := emails[id]
		if !found {
			return nil, fmt.Errorf("no account for booker %d", int64(id))
		}
		names = append(names, string(email))
	}
	slices.Sort(names)
	return names, nil
}
