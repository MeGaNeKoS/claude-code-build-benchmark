package booking

import (
	"slices"
	"time"

	"roombooking/services/accounts"
)

func (f *fakeStore) slotQueue(room Room, start time.Time, vacated BookingID) SlotQueue {
	queue := SlotQueue{Room: room, Start: start, Confirmed: f.confirmedExcept(room.ID, start, vacated)}
	for _, entry := range f.waitingStartedAt(room.ID, start) {
		queue.Waiting = append(queue.Waiting, QueuedEntry{
			Entry:        entry,
			HoldsHour:    f.holdsHourExcept(entry.Account, start, vacated),
			OtherWaiting: f.otherWaitingOf(entry),
		})
	}
	return queue
}

func (f *fakeStore) confirmedExcept(room RoomID, start time.Time, excluded BookingID) int {
	count := 0
	for _, booking := range f.bookings {
		if booking.ID != excluded && booking.State == StateConfirmed && booking.RoomID == room && booking.Start.Equal(start) {
			count++
		}
	}
	return count
}

func (f *fakeStore) holdsHourExcept(account accounts.AccountID, start time.Time, excluded BookingID) bool {
	for _, booking := range f.bookings {
		if booking.ID != excluded && booking.State == StateConfirmed && booking.Account == account && booking.Start.Equal(start) {
			return true
		}
	}
	return false
}

func (f *fakeStore) waitingStartedAt(room RoomID, start time.Time) []WaitingEntry {
	var waiting []WaitingEntry
	for _, entry := range f.entries {
		if entry.State == EntryWaiting && entry.RoomID == room && entry.Start.Equal(start) {
			waiting = append(waiting, entry)
		}
	}
	slices.SortStableFunc(waiting, func(a, b WaitingEntry) int {
		return a.JoinedAt.Compare(b.JoinedAt)
	})
	return waiting
}

func (f *fakeStore) waitingStartsAfter(room RoomID, after time.Time) []time.Time {
	var starts []time.Time
	for _, entry := range f.entries {
		if entry.State == EntryWaiting && entry.RoomID == room && entry.Start.After(after) && !slices.ContainsFunc(starts, entry.Start.Equal) {
			starts = append(starts, entry.Start)
		}
	}
	return starts
}

func (f *fakeStore) queuesAfter(room Room, after time.Time) []SlotQueue {
	var queues []SlotQueue
	for _, start := range f.waitingStartsAfter(room.ID, after) {
		queues = append(queues, f.slotQueue(room, start, ""))
	}
	return queues
}

func (f *fakeStore) otherWaitingOf(entry WaitingEntry) []WaitingEntry {
	var others []WaitingEntry
	for _, candidate := range f.entries {
		if candidate.ID != entry.ID && candidate.State == EntryWaiting && candidate.Account == entry.Account && candidate.Start.Equal(entry.Start) {
			others = append(others, candidate)
		}
	}
	return others
}

func (f *fakeStore) applyPromotion(promotion Promotion) error {
	if err := f.endEntries(promotion.Ended); err != nil {
		return err
	}
	f.bookings = append(f.bookings, promotion.Bookings...)
	return nil
}
