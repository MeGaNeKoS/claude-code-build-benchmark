package bookings_test

import (
	"fmt"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

const (
	bookingNotFoundCode  = "booking_not_found"
	bookingCancelledCode = "booking_cancelled"
	cancelPathFormat     = "/bookings/%d/cancel"
	cancelRaceSenders    = 2
)

func cancelRequest(token string, bookingID int64) harness.Request {
	return harness.Request{Method: http.MethodPost, Path: fmt.Sprintf(cancelPathFormat, bookingID), Authorization: harness.Bearer(token)}
}

func TestCancelOfAnotherAccountsBookingIsNotFound(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	bob := signedInMember(t, instance, bobEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	rows := []struct {
		name  string
		token string
		path  string
	}{
		{name: "another member", token: bob, path: fmt.Sprintf(cancelPathFormat, booked.ID)},
		{name: "the admin", token: instance.AdminToken(t), path: fmt.Sprintf(cancelPathFormat, booked.ID)},
		{name: "id 999", token: alice, path: bookingsPath + "/999/cancel"},
		{name: "id 0", token: alice, path: bookingsPath + "/0/cancel"},
		{name: "id abc", token: alice, path: bookingsPath + "/abc/cancel"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodPost, Path: row.path, Authorization: harness.Bearer(row.token)}).RequireProblem(t, http.StatusNotFound, bookingNotFoundCode)
			if status := instance.BookingRowOf(t, booked.ID).Status; status != "confirmed" {
				t.Errorf("booking status %q after refused cancel, want confirmed", status)
			}
		})
	}
}

func TestSecondCancelIsRefusedAndKeepsTheFirstTimestamp(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	instance.Clock.Advance(cancelDelay)
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK)
	first := instance.BookingRowOf(t, booked.ID)
	instance.Clock.Advance(cancelDelay)
	instance.CancelBooking(t, alice, booked.ID).RequireProblem(t, http.StatusConflict, bookingCancelledCode)
	second := instance.BookingRowOf(t, booked.ID)
	if first.CancelledAt == nil || second.CancelledAt == nil || *first.CancelledAt != *second.CancelledAt {
		t.Errorf("cancelled_at moved from %v to %v", first.CancelledAt, second.CancelledAt)
	}
}

func TestCancelOfAStartedSlotIsRefused(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	rows := []struct {
		name  string
		clock string
	}{
		{name: "exactly at the slot start", clock: tuesdaySlotStart},
		{name: "half an hour into the slot", clock: "2027-01-05T10:30:00+01:00"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			advanceClockTo(t, instance, row.clock)
			token := signInAgain(t, instance, aliceEmail)
			instance.CancelBooking(t, token, booked.ID).RequireProblem(t, http.StatusUnprocessableEntity, slotStartedCode)
			listed := myBookings(t, instance, token)
			if len(listed) != 1 || listed[0].ID != booked.ID || listed[0].Status != "confirmed" {
				t.Errorf("alice lists %+v, want the booking still confirmed", listed)
			}
		})
	}
}

func TestCancelledBookingWhoseSlotStartedIsBookingCancelled(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	instance.Clock.Advance(cancelDelay)
	instance.CancelBooking(t, alice, booked.ID).RequireStatus(t, http.StatusOK)
	advanceClockTo(t, instance, tuesdaySlotStart)
	token := signInAgain(t, instance, aliceEmail)
	instance.CancelBooking(t, token, booked.ID).RequireProblem(t, http.StatusConflict, bookingCancelledCode)
}

func TestCancelRequiresAToken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	instance.Do(t, harness.Request{Method: http.MethodPost, Path: fmt.Sprintf(cancelPathFormat, booked.ID)}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
}

func TestGetOnCancelPathIsNotAllowed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	response := instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf(cancelPathFormat, booked.ID), Authorization: harness.Bearer(alice)})
	response.RequireProblem(t, http.StatusMethodNotAllowed, methodNotAllowedCode)
	if allow := response.Header.Get("Allow"); allow != postAllowHeader {
		t.Errorf("Allow %q, want %q", allow, postAllowHeader)
	}
}

func TestConcurrentCancelsOfOneBookingCancelItOnce(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	alice := signedInMember(t, instance, aliceEmail)
	booked := bookSlot(t, instance, alice, hall.ID, tuesdaySlotStart)
	requests := make([]harness.Request, cancelRaceSenders)
	for index := range requests {
		requests[index] = cancelRequest(alice, booked.ID)
	}
	responses := sendAtOnce(t, instance, requests)
	confirmed, refused := 0, 0
	for _, response := range responses {
		switch response.Status {
		case http.StatusOK:
			confirmed++
		case http.StatusConflict:
			if response.Problem(t).Code == bookingCancelledCode {
				refused++
			}
		}
	}
	if confirmed != 1 || refused != 1 {
		t.Errorf("got %d cancelled and %d booking_cancelled, want 1 and 1", confirmed, refused)
	}
	if row := instance.BookingRowOf(t, booked.ID); row.Status != cancelledStatus || row.CancelledAt == nil {
		t.Errorf("row %+v, want cancelled once with cancelled_at set", row)
	}
}
