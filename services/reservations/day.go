package reservations

import (
	"context"
	"slices"
	"time"

	"room-booking/services/accounts"
)

func (s *Service) Day(ctx context.Context, actor accounts.Actor, filter DayFilter) ([]DayRoom, error) {
	now := s.now()
	from, until := scanBounds(filter.Date)
	snapshot, err := s.store.DaySnapshot(ctx, DayWindow{RoomID: filter.RoomID, From: from, Until: until, Now: now})
	if err != nil {
		return nil, err
	}
	byRoom := make(map[RoomID][]DayBooking)
	for _, booking := range snapshot.Bookings {
		booking.Booking = s.localBooking(booking.Booking)
		if dateOf(booking.Start) == filter.Date {
			byRoom[booking.RoomID] = append(byRoom[booking.RoomID], booking)
		}
	}
	day := make([]DayRoom, 0, len(snapshot.Rooms))
	for _, room := range snapshot.Rooms {
		scheduled := slotsOnDay(room.Ranges, filter.Date, s.zone)
		slots := mergeDaySlots(scheduled, byRoom[room.ID], now, actor.Role)
		if room.DeletedAt == nil || len(slots) > 0 {
			day = append(day, DayRoom{Room: room, Slots: slots})
		}
	}
	if filter.RoomID != nil && len(day) == 0 {
		return nil, ErrNotFound
	}
	return day, nil
}

func mergeDaySlots(scheduled []SlotCount, bookings []DayBooking, now time.Time, role accounts.Role) []SlotCount {
	slots := make(map[int64]SlotCount, len(scheduled))
	for _, slot := range scheduled {
		slots[slot.Start.Unix()] = slot
	}
	for _, booking := range bookings {
		key := booking.Start.Unix()
		slot, exists := slots[key]
		if !exists {
			if booking.Start.After(now) {
				continue
			}
			slot.Slot = booking.Slot
		}
		if booking.Status == Confirmed {
			slot.Count++
			if role == accounts.RoleAdmin {
				slot.Bookings = append(slot.Bookings, BookingGuest{ID: booking.ID, Email: booking.Email})
			}
		}
		slots[key] = slot
	}
	ordered := make([]SlotCount, 0, len(slots))
	for _, slot := range slots {
		ordered = append(ordered, slot)
	}
	slices.SortFunc(ordered, func(a, b SlotCount) int { return a.Start.Compare(b.Start) })
	return ordered
}
