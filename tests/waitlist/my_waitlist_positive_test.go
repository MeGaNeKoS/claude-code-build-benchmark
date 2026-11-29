package waitlist

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

func TestOwnWaitlistListsMyEntriesByStartThenRoom(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	alpha := createRoom(t, baseURL, admin, "Alpha", 1, hoursEveryDay(openHour, closeHour))
	beta := createRoom(t, baseURL, admin, "Beta", 1, hoursEveryDay(openHour, closeHour))
	fillSeat(t, baseURL, alpha, slotStart, "holder-alpha-early@example.com")
	fillSeat(t, baseURL, beta, slotStart, "holder-beta-early@example.com")
	fillSeat(t, baseURL, alpha, laterSlotStart, "holder-alpha-late@example.com")
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	other := testapp.MemberToken(t, baseURL, "other@example.com")
	for _, join := range []struct {
		token  string
		roomID int64
		start  string
	}{
		{member, beta, slotStart},
		{member, alpha, laterSlotStart},
		{member, alpha, slotStart},
		{other, alpha, laterSlotStart},
	} {
		if got := joinWaitlistFor(t, baseURL, join.token, join.roomID, join.start); got.status != http.StatusCreated {
			t.Fatalf("join room %d at %s: status = %d, want %d; body %s", join.roomID, join.start, got.status, http.StatusCreated, got.body)
		}
	}

	listed := decodeOwnWaitlist(t, listOwnWaitlist(t, baseURL, member))

	want := []ownEntryReply{
		{RoomID: alpha, RoomName: "Alpha", Start: slotStart, End: slotEnd, JoinedAt: joinedAtInstant},
		{RoomID: beta, RoomName: "Beta", Start: slotStart, End: slotEnd, JoinedAt: joinedAtInstant},
		{RoomID: alpha, RoomName: "Alpha", Start: laterSlotStart, End: "2026-01-02T12:00:00Z", JoinedAt: joinedAtInstant},
	}
	if !slices.Equal(listed.Entries, want) {
		t.Errorf("entries = %+v, want %+v", listed.Entries, want)
	}
}

func TestOwnWaitlistDropsEntriesOnceTheirSlotStarts(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Alpha", 1, hoursEveryDay(openHour, closeHour))
	fillSeat(t, baseURL, roomID, sameDaySlotStart, "holder-early@example.com")
	fillSeat(t, baseURL, roomID, sameDayLaterStart, "holder-late@example.com")
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	for _, start := range []string{sameDaySlotStart, sameDayLaterStart} {
		if got := joinWaitlistFor(t, baseURL, member, roomID, start); got.status != http.StatusCreated {
			t.Fatalf("join at %s: status = %d, want %d; body %s", start, got.status, http.StatusCreated, got.body)
		}
	}
	program.Clock.Set(time.Date(2026, time.January, 1, 10, 30, 0, 0, time.UTC))

	listed := decodeOwnWaitlist(t, listOwnWaitlist(t, baseURL, member))

	if len(listed.Entries) != 1 || listed.Entries[0].Start != sameDayLaterStart {
		t.Errorf("entries = %+v, want only the entry starting %s", listed.Entries, sameDayLaterStart)
	}
}

func TestOwnWaitlistIsAnEmptyListWithoutEntries(t *testing.T) {
	t.Parallel()
	_, baseURL, _ := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")

	got := listOwnWaitlist(t, baseURL, member)

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	if listed := decodeOwnWaitlist(t, got); listed.Entries == nil || len(listed.Entries) != 0 {
		t.Errorf("entries = %v, want an empty array", listed.Entries)
	}
}
