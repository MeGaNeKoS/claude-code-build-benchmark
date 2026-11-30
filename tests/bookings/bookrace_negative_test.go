package bookings_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"roombooking/tests/harness"
)

func TestRaceForOneSeatLeavesOneBooking(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, harness.AlwaysOpenHours())
	requests := make([]harness.Request, 0, raceMembers)
	for index := range raceMembers {
		token := signedInMember(t, instance, fmt.Sprintf("racer%d@example.test", index))
		requests = append(requests, harness.BookingRequest(t, token, hall.ID, tuesdaySlotStart))
	}
	responses := sendAtOnce(t, instance, requests)
	requireSeatsRaced(t, responses, 1)
	if seats := seatsTakenAt(t, instance, instance.AdminToken(t), hall.ID, tuesdayDate, tuesdaySlotStart); seats != 1 {
		t.Errorf("seats taken %d, want 1", seats)
	}
}

func TestRaceForFiveSeatsLeavesFiveBookings(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 5, harness.AlwaysOpenHours())
	requests := make([]harness.Request, 0, raceMembers)
	for index := range raceMembers {
		token := signedInMember(t, instance, fmt.Sprintf("racer%d@example.test", index))
		requests = append(requests, harness.BookingRequest(t, token, hall.ID, tuesdaySlotStart))
	}
	responses := sendAtOnce(t, instance, requests)
	requireSeatsRaced(t, responses, 5)
	if seats := seatsTakenAt(t, instance, instance.AdminToken(t), hall.ID, tuesdayDate, tuesdaySlotStart); seats != 5 {
		t.Errorf("seats taken %d, want 5", seats)
	}
}

func TestRaceForTwoRoomsAtOneHourLeavesOneBooking(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	roomA := createRoom(t, instance, "Room A", 5, harness.AlwaysOpenHours())
	roomB := createRoom(t, instance, "Room B", 5, harness.AlwaysOpenHours())
	member := signedInMember(t, instance, "member@example.test")
	requests := []harness.Request{
		harness.BookingRequest(t, member, roomA.ID, tuesdaySlotStart),
		harness.BookingRequest(t, member, roomB.ID, tuesdaySlotStart),
	}
	responses := sendAtOnce(t, instance, requests)
	created, refused := 0, 0
	for _, response := range responses {
		switch response.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			refused++
			if code := response.Problem(t).Code; code != alreadyBookedCode {
				t.Errorf("refused with %q, want %q", code, alreadyBookedCode)
			}
		default:
			t.Errorf("status %d, want 201 or 409", response.Status)
		}
	}
	if created != 1 || refused != 1 {
		t.Errorf("%d created and %d refused, want 1 and 1", created, refused)
	}
	if held := len(myBookings(t, instance, member)); held != 1 {
		t.Errorf("member lists %d bookings, want 1", held)
	}
}

func sendAtOnce(t *testing.T, instance *harness.Instance, requests []harness.Request) []harness.Response {
	t.Helper()
	responses := make([]harness.Response, len(requests))
	errs := make([]error, len(requests))
	var senders sync.WaitGroup
	for index := range requests {
		senders.Go(func() {
			responses[index], errs[index] = instance.TryDo(requests[index])
		})
	}
	senders.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
	}
	return responses
}

func requireSeatsRaced(t *testing.T, responses []harness.Response, seats int) {
	t.Helper()
	created, refused := 0, 0
	for _, response := range responses {
		switch response.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			refused++
			if code := response.Problem(t).Code; code != slotFullCode {
				t.Errorf("refused with %q, want %q", code, slotFullCode)
			}
		default:
			t.Errorf("status %d, want 201 or 409", response.Status)
		}
	}
	if created != seats || refused != len(responses)-seats {
		t.Errorf("%d created and %d refused, want %d and %d", created, refused, seats, len(responses)-seats)
	}
}
