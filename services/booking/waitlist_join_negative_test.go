package booking

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCheckJoinRefusesEachRuleInOrder(t *testing.T) {
	full := Room{ID: "room-1", Capacity: 1, Hours: openEveryDay}
	tomorrowTen := time.Date(2026, time.June, 2, 10, 0, 0, 0, time.UTC)
	now := mustEntryJoinedAt(t)
	rows := []struct {
		label string
		view  JoinView
		start time.Time
		now   time.Time
		want  error
	}{
		{"off the hour", JoinView{Slot: SlotView{Room: full, Confirmed: 1}}, time.Date(2026, time.June, 2, 10, 30, 0, 0, time.UTC), now, ErrSlotNotOnHour},
		{"closed hour", JoinView{Slot: SlotView{Room: Room{ID: "room-1", Capacity: 1, Hours: validHours}, Confirmed: 1}}, tomorrowTen, now, ErrSlotClosed},
		{"started", JoinView{Slot: SlotView{Room: full, Confirmed: 1}}, tomorrowTen, tomorrowTen, ErrSlotStarted},
		{"too far ahead", JoinView{Slot: SlotView{Room: full, Confirmed: 1}}, time.Date(2026, time.July, 2, 10, 0, 0, 0, time.UTC), now, ErrSlotTooFarAhead},
		{"free seat", JoinView{Slot: SlotView{Room: full, Confirmed: 0}}, tomorrowTen, now, ErrSlotHasFreeSeats},
		{"free seat and caller holds the hour", JoinView{Slot: SlotView{Room: full, Confirmed: 0, HolderHasHour: true}}, tomorrowTen, now, ErrSlotHasFreeSeats},
		{"caller holds the hour", JoinView{Slot: SlotView{Room: full, Confirmed: 1, HolderHasHour: true}}, tomorrowTen, now, ErrAlreadyBookedThisHour},
		{"caller already waiting", JoinView{Slot: SlotView{Room: full, Confirmed: 1}, AlreadyWaiting: true}, tomorrowTen, now, ErrAlreadyWaiting},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			err := checkJoin(row.view, row.start, row.now, time.UTC)
			if !errors.Is(err, row.want) {
				t.Fatalf("checkJoin = %v, want %v", err, row.want)
			}
		})
	}
}

func TestJoinWaitlistRefusesAndStoresNothing(t *testing.T) {
	rows := []struct {
		label  string
		store  *fakeStore
		roomID RoomID
		start  time.Time
		want   error
	}{
		{"missing room", fullRoomStore(), "room-9", juneAt(2, 10), ErrRoomNotFound},
		{"off the hour", fullRoomStore(), "room-1", time.Date(2026, time.June, 2, 10, 30, 0, 0, time.UTC), ErrSlotNotOnHour},
		{"slot started", fullRoomStore(), "room-1", juneAt(1, 7), ErrSlotStarted},
		{"too far ahead", fullRoomStore(), "room-1", time.Date(2026, time.July, 2, 10, 0, 0, 0, time.UTC), ErrSlotTooFarAhead},
		{"slot with a free seat", emptyRoomStore(), "room-1", juneAt(2, 10), ErrSlotHasFreeSeats},
		{"caller holds the hour in another room", holdsOtherRoomStore(), "room-1", juneAt(2, 10), ErrAlreadyBookedThisHour},
		{"caller already waiting", alreadyWaitingStore(), "room-1", juneAt(2, 10), ErrAlreadyWaiting},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			service := rigWithEmails(row.store, &fakeEmails{}, mustEntryJoinedAt(t))
			storedBefore := len(row.store.entries)

			_, err := service.JoinWaitlist(context.Background(), testCaller, row.roomID, row.start)
			if !errors.Is(err, row.want) {
				t.Fatalf("JoinWaitlist = %v, want %v", err, row.want)
			}
			if len(row.store.entries) != storedBefore {
				t.Fatalf("refused join stored an entry: %+v", row.store.entries)
			}
		})
	}
}

func holdsOtherRoomStore() *fakeStore {
	store := fullRoomStore()
	store.rooms = append(store.rooms, Room{ID: "room-2", Name: "Lab", Capacity: 2, Hours: openEveryDay})
	store.bookings = append(store.bookings, Booking{ID: "b-mine", Account: "account-1", RoomID: "room-2", Start: juneAt(2, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9)})
	return store
}

func alreadyWaitingStore() *fakeStore {
	store := fullRoomStore()
	store.entries = []WaitingEntry{entryAt("entry-1", "account-1", "room-1", juneAt(2, 10), EntryWaiting)}
	return store
}
