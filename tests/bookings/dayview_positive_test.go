package bookings_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	wednesdayDate             = "2027-01-06"
	aliceEmail                = "alice@example.test"
	bobEmail                  = "bob@example.test"
	carolEmail                = "carol@example.test"
	lateSlotStart             = "2027-01-05T23:00:00+01:00"
	midnightSlotStart         = "2027-01-06T00:00:00+01:00"
	tuesdayEightStart         = "2027-01-05T08:00:00+01:00"
	tuesdayNineStart          = "2027-01-05T09:00:00+01:00"
	tuesdayElevenStart        = "2027-01-05T11:00:00+01:00"
	tuesdayEightEnd           = "2027-01-05T09:00:00+01:00"
	tuesdayNineEnd            = "2027-01-05T10:00:00+01:00"
	tuesdayElevenEnd          = "2027-01-05T12:00:00+01:00"
	fallDayDate               = "2027-10-31"
	springDayDate             = "2027-03-28"
	fallDayPrimarySlotCount   = 25
	springDayPrimarySlotCount = 23
)

type seatExpectation struct {
	start string
	end   string
	seats int
}

func TestDayViewListsOpeningHourSlotsWithSeatsTaken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, map[string]any{"tuesday": map[string]int{"open": 8, "close": 12}})
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	carol := signedInMember(t, instance, carolEmail)
	bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	bookSlot(t, instance, bob, hall.ID, tuesdaySlotStart)
	cancelled := bookSlot(t, instance, carol, hall.ID, tuesdayElevenStart)
	instance.CancelBooking(t, carol, cancelled.ID).RequireStatus(t, http.StatusOK)
	view := dayViewOf(t, instance, alice, hall.ID, tuesdayDate)
	if view.RoomID != hall.ID || view.Date != tuesdayDate {
		t.Errorf("room %d date %q, want %d and %s", view.RoomID, view.Date, hall.ID, tuesdayDate)
	}
	want := []seatExpectation{
		{start: tuesdayEightStart, end: tuesdayEightEnd, seats: 0},
		{start: tuesdayNineStart, end: tuesdayNineEnd, seats: 0},
		{start: tuesdaySlotStart, end: tuesdaySlotEnd, seats: 2},
		{start: tuesdayElevenStart, end: tuesdayElevenEnd, seats: 0},
	}
	if len(view.Slots) != len(want) {
		t.Fatalf("day view lists %d slots, want %d", len(view.Slots), len(want))
	}
	for index, expected := range want {
		slot := view.Slots[index]
		if slot.Start != expected.start || slot.End != expected.end || slot.Capacity != 3 || slot.SeatsTaken != expected.seats {
			t.Errorf("slot %d is %s to %s capacity %d seats %d, want %s to %s capacity 3 seats %d", index, slot.Start, slot.End, slot.Capacity, slot.SeatsTaken, expected.start, expected.end, expected.seats)
		}
	}
}

func TestBookersAreListedOnlyForTheAdmin(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, map[string]any{"tuesday": map[string]int{"open": 8, "close": 12}})
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	carol := signedInMember(t, instance, carolEmail)
	bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	bookSlot(t, instance, bob, hall.ID, tuesdaySlotStart)
	adminView := dayViewOf(t, instance, instance.AdminToken(t), hall.ID, tuesdayDate)
	for _, slot := range adminView.Slots {
		if slot.Bookers == nil {
			t.Errorf("admin sees no bookers key on %s", slot.Start)
			continue
		}
		want := []string{}
		if slot.Start == tuesdaySlotStart {
			want = []string{aliceEmail, bobEmail}
		}
		if !reflect.DeepEqual(*slot.Bookers, want) {
			t.Errorf("bookers on %s are %v, want %v", slot.Start, *slot.Bookers, want)
		}
	}
	memberBody := instance.DayView(t, carol, hall.ID, tuesdayDate).RequireStatus(t, http.StatusOK).Body
	var raw struct {
		Slots []map[string]any `json:"slots"`
	}
	if err := json.Unmarshal(memberBody, &raw); err != nil {
		t.Fatalf("decode member day view: %v", err)
	}
	for _, slot := range raw.Slots {
		if _, present := slot["bookers"]; present {
			t.Errorf("member sees a bookers key on %v", slot["start"])
		}
	}
	for _, email := range []string{aliceEmail, bobEmail} {
		if strings.Contains(string(memberBody), email) {
			t.Errorf("member day view contains %s", email)
		}
	}
}

func TestClosedWeekdayHasNoSlots(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 3, map[string]any{"tuesday": map[string]int{"open": 8, "close": 12}})
	response := instance.DayView(t, signedInMember(t, instance, carolEmail), hall.ID, wednesdayDate).RequireStatus(t, http.StatusOK)
	if !strings.Contains(string(response.Body), `"slots":[]`) {
		t.Errorf("body %s, want an empty slots array", response.Body)
	}
}

func TestDayBoundariesFollowTheRoomsZone(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, alice, hall.ID, lateSlotStart)
	bookSlot(t, instance, alice, hall.ID, midnightSlotStart)
	requireSeatsOnlyAt(t, dayViewOf(t, instance, alice, hall.ID, tuesdayDate), lateSlotStart)
	requireSeatsOnlyAt(t, dayViewOf(t, instance, alice, hall.ID, wednesdayDate), midnightSlotStart)
}

func TestDayViewsOnDaylightSavingChangeDaysCountAbsoluteHours(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	instance.Clock.Advance(daysFromStartToOctober30*24*time.Hour + extraHoursToOctober30*time.Hour)
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, alice, hall.ID, fallBackSlotEarlier)
	bookSlot(t, instance, alice, hall.ID, fallBackSlotLater)
	fall := dayViewOf(t, instance, alice, hall.ID, fallDayDate)
	if len(fall.Slots) != fallDayPrimarySlotCount {
		t.Errorf("fall back day lists %d slots, want %d", len(fall.Slots), fallDayPrimarySlotCount)
	}
	requireSeatsOnlyAt(t, fall, fallBackSlotEarlier, fallBackSlotLater)
	spring := dayViewOf(t, instance, alice, hall.ID, springDayDate)
	if len(spring.Slots) != springDayPrimarySlotCount {
		t.Errorf("spring forward day lists %d slots, want %d", len(spring.Slots), springDayPrimarySlotCount)
	}
	for _, slot := range spring.Slots {
		if strings.HasPrefix(slot.Start, "2027-03-28T02:00") {
			t.Errorf("spring forward day lists a slot at local 02:00: %s", slot.Start)
		}
	}
}

func requireSeatsOnlyAt(t *testing.T, view dayViewBody, starts ...string) {
	t.Helper()
	taken := make(map[string]int)
	for _, slot := range view.Slots {
		if slot.SeatsTaken != 0 {
			taken[slot.Start] = slot.SeatsTaken
		}
	}
	want := make(map[string]int, len(starts))
	for _, start := range starts {
		want[start] = 1
	}
	if !reflect.DeepEqual(taken, want) {
		t.Errorf("seats taken %v, want %v", taken, want)
	}
}
