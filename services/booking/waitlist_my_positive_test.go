package booking

import (
	"context"
	"testing"

	"roombooking/services/accounts"
)

func myEntriesStore() *fakeStore {
	return &fakeStore{
		rooms: []Room{{ID: "room-1", Name: "Blue", Capacity: 1, Hours: openEveryDay}},
		entries: []WaitingEntry{
			entryAt("e-today", "account-1", "room-1", juneAt(1, 10), EntryWaiting),
			entryAt("e-day-30", "account-1", "room-1", juneAt(1, 10).AddDate(0, 0, 30), EntryWaiting),
			entryAt("e-day-31", "account-1", "room-1", juneAt(1, 10).AddDate(0, 0, 31), EntryWaiting),
			entryAt("e-day-2", "account-1", "room-1", juneAt(1, 10).AddDate(0, 0, 2), EntryWithdrawn),
			entryAt("e-other", "account-2", "room-1", juneAt(1, 10), EntryWaiting),
		},
	}
}

func TestMyWaitlistEntriesDefaultsToTodayThroughThirtyDays(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myEntriesStore(), &fakeEmails{}, mustParseInstant(t, joinNowText))

	listed, err := service.MyWaitlistEntries(context.Background(), member, nil, nil)
	if err != nil {
		t.Fatalf("MyWaitlistEntries: %v", err)
	}
	assertListedEntryIDs(t, listed, []EntryID{"e-today", "e-day-2", "e-day-30"})
	if listed[0].RoomName != "Blue" {
		t.Fatalf("listing room name = %q, want Blue", listed[0].RoomName)
	}
}

func TestMyWaitlistEntriesFromOnlyStartsAtThatDay(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myEntriesStore(), &fakeEmails{}, mustParseInstant(t, joinNowText))
	from := mustLocalDate(t, "2026-07-02")

	listed, err := service.MyWaitlistEntries(context.Background(), member, &from, nil)
	if err != nil {
		t.Fatalf("MyWaitlistEntries: %v", err)
	}
	assertListedEntryIDs(t, listed, []EntryID{"e-day-31"})
}

func TestMyWaitlistEntriesBothDatesGiveExactlyThatWindow(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myEntriesStore(), &fakeEmails{}, mustParseInstant(t, joinNowText))
	from := mustLocalDate(t, "2026-06-01")
	to := mustLocalDate(t, "2026-06-01")

	listed, err := service.MyWaitlistEntries(context.Background(), member, &from, &to)
	if err != nil {
		t.Fatalf("MyWaitlistEntries: %v", err)
	}
	assertListedEntryIDs(t, listed, []EntryID{"e-today"})
}
