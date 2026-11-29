package bookings

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

func TestDayViewCountsConfirmedSeatsPerSlot(t *testing.T) {
	t.Parallel()
	program, baseURL, admin := startedProgram(t, testapp.Options{})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	second := testapp.MemberToken(t, baseURL, "second@example.com")
	third := testapp.MemberToken(t, baseURL, "third@example.com")
	roomID := createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(8, 12))
	bookRoom(t, baseURL, member, roomID, "2026-01-02T09:00:00Z")
	bookRoom(t, baseURL, second, roomID, "2026-01-02T09:00:00Z")
	bookRoom(t, baseURL, third, roomID, "2026-01-02T11:00:00Z")
	cancelled := decodeBooking(t, bookRoom(t, baseURL, member, roomID, "2026-01-02T10:00:00Z"))
	execStatement(t, program.DatabasePath, "UPDATE bookings SET status = ? WHERE id = ?", "cancelled", cancelled.ID)
	want := []daySlotReply{
		{Start: "2026-01-02T08:00:00Z", End: "2026-01-02T09:00:00Z", Capacity: 3, Taken: 0},
		{Start: "2026-01-02T09:00:00Z", End: "2026-01-02T10:00:00Z", Capacity: 3, Taken: 2},
		{Start: "2026-01-02T10:00:00Z", End: "2026-01-02T11:00:00Z", Capacity: 3, Taken: 0},
		{Start: "2026-01-02T11:00:00Z", End: "2026-01-02T12:00:00Z", Capacity: 3, Taken: 1},
	}

	view := getDay(t, baseURL, member, roomID, "2026-01-02")

	if view.RoomID != roomID || view.Date != "2026-01-02" {
		t.Errorf("room_id = %d, date = %q; want %d, 2026-01-02", view.RoomID, view.Date, roomID)
	}
	if !reflect.DeepEqual(view.Slots, want) {
		t.Fatalf("slots = %+v, want %+v", view.Slots, want)
	}
}

func TestDayViewShowsBookersOnlyToAdmins(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	first := testapp.MemberToken(t, baseURL, "first@example.com")
	second := testapp.MemberToken(t, baseURL, "second@example.com")
	roomID := createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(8, 12))
	bookRoom(t, baseURL, second, roomID, "2026-01-02T09:00:00Z")
	bookRoom(t, baseURL, first, roomID, "2026-01-02T09:00:00Z")

	asAdmin := getDay(t, baseURL, admin, roomID, "2026-01-02")

	if got := asAdmin.Slots[0].BookedBy; got == nil || len(*got) != 0 {
		t.Errorf("08:00 booked_by = %v, want an empty list", got)
	}
	wantBookers := []string{"first@example.com", "second@example.com"}
	if got := asAdmin.Slots[1].BookedBy; got == nil || !reflect.DeepEqual(*got, wantBookers) {
		t.Errorf("09:00 booked_by = %v, want %v", got, wantBookers)
	}

	got := send(t, http.MethodGet, baseURL+dayPath(roomID, "2026-01-02"), first, nil)
	var memberView struct {
		Slots []map[string]json.RawMessage `json:"slots"`
	}
	if err := json.Unmarshal(got.body, &memberView); err != nil {
		t.Fatalf("decode member day view from %s: %v", got.body, err)
	}
	for index, slot := range memberView.Slots {
		if _, present := slot["booked_by"]; present {
			t.Errorf("member slot %d carries booked_by, want the key absent", index)
		}
	}
}

func TestDayViewAnswersClosedAndOutOfRangeDates(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		date      string
		wantSlots int
	}{
		{"a closed Sunday", "2026-01-04", 0},
		{"a date a year back", "2025-01-02", 10},
		{"a date 60 days ahead", "2026-03-02", 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			roomID := createRoom(t, baseURL, admin, "Day room", 3, hoursWithClosedDay(openHour, closeHour, "sunday"))

			view := getDay(t, baseURL, member, roomID, tc.date)

			if view.Slots == nil {
				t.Fatalf("slots is null, want an array")
			}
			if len(view.Slots) != tc.wantSlots {
				t.Errorf("slots = %d, want %d", len(view.Slots), tc.wantSlots)
			}
		})
	}
}

func TestDayViewOnDSTDaysFollowsTheRealClock(t *testing.T) {
	t.Parallel()
	newYork := loadZone(t, newYorkZone)
	clock := testapp.NewClock(time.Date(2026, time.October, 20, 12, 0, 0, 0, time.UTC))
	_, baseURL, admin := startedProgram(t, testapp.Options{Location: newYork, Clock: clock})
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	roomID := createRoom(t, baseURL, admin, "Sunday room", 4, hoursEveryDay(0, fullDayClose))

	spring := getDay(t, baseURL, member, roomID, "2026-03-08")

	if len(spring.Slots) != 23 {
		t.Fatalf("spring day slots = %d, want 23", len(spring.Slots))
	}
	for _, slot := range spring.Slots {
		if localHour(t, slot.Start, newYork) == 2 {
			t.Errorf("spring day has a slot at local 02:00: %s", slot.Start)
		}
	}

	bookRoom(t, baseURL, member, roomID, "2026-11-01T05:00:00Z")
	fall := getDay(t, baseURL, member, roomID, "2026-11-01")

	if len(fall.Slots) != 25 {
		t.Fatalf("fall day slots = %d, want 25", len(fall.Slots))
	}
	var repeated []daySlotReply
	for _, slot := range fall.Slots {
		if localHour(t, slot.Start, newYork) == 1 {
			repeated = append(repeated, slot)
		}
	}
	if len(repeated) != 2 || repeated[0].Start == repeated[1].Start {
		t.Fatalf("local 01:00 slots = %+v, want two with different instants", repeated)
	}
	if repeated[0].Taken != 1 || repeated[1].Taken != 0 {
		t.Errorf("taken at the two 01:00 slots = %d and %d, want 1 and 0", repeated[0].Taken, repeated[1].Taken)
	}
}

func localHour(t testing.TB, instant string, location *time.Location) int {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, instant)
	if err != nil {
		t.Fatalf("parse slot start %q: %v", instant, err)
	}
	return parsed.In(location).Hour()
}
