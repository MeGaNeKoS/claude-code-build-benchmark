package bookings_test

import (
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	memberPassword        = "correct-horse-battery-staple"
	hallName              = "Hall"
	invalidFieldCode      = "invalid_field"
	invalidRequestCode    = "invalid_request"
	unauthenticatedCode   = "unauthenticated"
	roomNotFoundCode      = "room_not_found"
	slotStartedCode       = "slot_started"
	slotNotOnGridCode     = "slot_not_on_grid"
	slotBeyondHorizonCode = "slot_beyond_horizon"
	outsideHoursCode      = "outside_opening_hours"
	alreadyBookedCode     = "already_booked_that_hour"
	slotFullCode          = "slot_full"
	slotFieldName         = "slot_start"
	tuesdayDate           = "2027-01-05"
	tuesdaySlotStart      = "2027-01-05T10:00:00+01:00"
	tuesdaySlotEnd        = "2027-01-05T11:00:00+01:00"
	raceMembers           = 10
)

type roomView struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type bookingView struct {
	ID          int64   `json:"id"`
	RoomID      int64   `json:"room_id"`
	RoomName    string  `json:"room_name"`
	SlotStart   string  `json:"slot_start"`
	SlotEnd     string  `json:"slot_end"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CancelledAt *string `json:"cancelled_at"`
}

type myBookingsView struct {
	Bookings []bookingView `json:"bookings"`
}

type dayViewSlot struct {
	Start      string    `json:"start"`
	End        string    `json:"end"`
	Capacity   int       `json:"capacity"`
	SeatsTaken int       `json:"seats_taken"`
	Bookers    *[]string `json:"bookers"`
}

type dayViewBody struct {
	RoomID int64         `json:"room_id"`
	Date   string        `json:"date"`
	Slots  []dayViewSlot `json:"slots"`
}

func weekdayHours() map[string]any {
	day := map[string]int{"open": 8, "close": 20}
	return map[string]any{"monday": day, "tuesday": day, "wednesday": day, "thursday": day, "friday": day}
}

func signedInMember(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	instance.SignUp(t, email, memberPassword)
	return instance.SignIn(t, email, memberPassword)
}

func createRoom(t *testing.T, instance *harness.Instance, name string, capacity int, hours map[string]any) roomView {
	t.Helper()
	var room roomView
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, name, capacity, hours)).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room
}

func bookSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) bookingView {
	t.Helper()
	var booking bookingView
	instance.Book(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	return booking
}

func myBookings(t *testing.T, instance *harness.Instance, token string) []bookingView {
	t.Helper()
	var mine myBookingsView
	instance.MyBookings(t, token).RequireStatus(t, http.StatusOK).Decode(t, &mine)
	return mine.Bookings
}

func dayViewOf(t *testing.T, instance *harness.Instance, token string, roomID int64, date string) dayViewBody {
	t.Helper()
	var view dayViewBody
	instance.DayView(t, token, roomID, date).RequireStatus(t, http.StatusOK).Decode(t, &view)
	return view
}

func seatsTakenAt(t *testing.T, instance *harness.Instance, token string, roomID int64, date, slotStart string) int {
	t.Helper()
	var view dayViewBody
	instance.DayView(t, token, roomID, date).RequireStatus(t, http.StatusOK).Decode(t, &view)
	for _, slot := range view.Slots {
		if slot.Start == slotStart {
			return slot.SeatsTaken
		}
	}
	t.Fatalf("day view has no slot starting %s", slotStart)
	return 0
}

func requireFirstFieldError(t *testing.T, problem harness.Problem, field string) {
	t.Helper()
	if len(problem.Errors) == 0 {
		t.Fatalf("errors is empty, want a first error naming %q", field)
	}
	if got := problem.Errors[0].Field; got != field {
		t.Errorf("first error field %q, want %q", got, field)
	}
}
