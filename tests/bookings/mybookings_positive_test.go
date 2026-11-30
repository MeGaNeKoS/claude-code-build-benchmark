package bookings_test

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	tuesdayNineThirty         = "2027-01-05T09:30:00+01:00"
	tuesdayNineFiftyNineFifty = "2027-01-05T09:59:59+01:00"
	wednesdayTenStart         = "2027-01-06T10:00:00+01:00"
)

func advanceClockTo(t *testing.T, instance *harness.Instance, raw string) {
	t.Helper()
	target := mustParseInstant(t, raw)
	instance.Clock.Advance(target.Sub(instance.Clock.Now()))
}

func mustParseInstant(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func slotStartsOf(bookings []bookingView) []string {
	starts := make([]string, 0, len(bookings))
	for _, booking := range bookings {
		starts = append(starts, booking.SlotStart)
	}
	return starts
}

func TestMyBookingsListsOwnConfirmedBookingsInSlotOrder(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	first := createRoom(t, instance, "First", 5, harness.AlwaysOpenHours())
	second := createRoom(t, instance, "Second", 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	carol := signedInMember(t, instance, carolEmail)
	aliceElevenAM := bookSlot(t, instance, alice, first.ID, tuesdayElevenStart)
	aliceNineAM := bookSlot(t, instance, alice, second.ID, tuesdayNineStart)
	cancelled := bookSlot(t, instance, alice, first.ID, wednesdayTenStart)
	instance.CancelBooking(t, alice, cancelled.ID).RequireStatus(t, http.StatusOK)
	bobNineAM := bookSlot(t, instance, bob, first.ID, tuesdayNineStart)
	if got, want := myBookings(t, instance, alice), []bookingView{aliceNineAM, aliceElevenAM}; !reflect.DeepEqual(got, want) {
		t.Errorf("alice lists %+v, want %+v", got, want)
	}
	if got, want := myBookings(t, instance, bob), []bookingView{bobNineAM}; !reflect.DeepEqual(got, want) {
		t.Errorf("bob lists %+v, want %+v", got, want)
	}
	response := instance.MyBookings(t, carol).RequireStatus(t, http.StatusOK)
	if !strings.Contains(string(response.Body), `"bookings":[]`) {
		t.Errorf("body %s, want an empty bookings array", response.Body)
	}
}

func TestMyBookingsFollowTheSlotEnd(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, alice, hall.ID, tuesdayNineStart)
	bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	rows := []struct {
		name  string
		clock string
		want  []string
	}{
		{name: "09:30, slot in progress", clock: tuesdayNineThirty, want: []string{tuesdayNineStart, tuesdaySlotStart}},
		{name: "09:59:59, slot in progress", clock: tuesdayNineFiftyNineFifty, want: []string{tuesdayNineStart, tuesdaySlotStart}},
		{name: "10:00, first slot ended", clock: tuesdaySlotStart, want: []string{tuesdaySlotStart}},
		{name: "11:00, both ended", clock: tuesdaySlotEnd, want: []string{}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			advanceClockTo(t, instance, row.clock)
			listed := myBookings(t, instance, signInAgain(t, instance, aliceEmail))
			if got := slotStartsOf(listed); !reflect.DeepEqual(got, row.want) {
				t.Errorf("listed slots %v, want %v", got, row.want)
			}
		})
	}
}

func TestInProgressBookingSurvivesRoomDeletion(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, alice, hall.ID, tuesdayNineStart)
	advanceClockTo(t, instance, tuesdayNineThirty)
	instance.DeleteRoom(t, instance.AdminToken(t), hall.ID).RequireStatus(t, http.StatusNoContent)
	listed := myBookings(t, instance, signInAgain(t, instance, aliceEmail))
	if len(listed) != 1 {
		t.Fatalf("alice lists %d bookings, want 1", len(listed))
	}
	if listed[0].RoomName != hallName || listed[0].SlotStart != tuesdayNineStart || listed[0].RoomID != hall.ID {
		t.Errorf("listed %+v, want room %d %s at %s", listed[0], hall.ID, hallName, tuesdayNineStart)
	}
}

func signInAgain(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	return instance.SignIn(t, email, memberPassword)
}
