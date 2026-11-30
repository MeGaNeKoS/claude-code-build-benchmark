package rooms_test

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	bigHallName                = "Big hall"
	shopName                   = "Shop"
	oldName                    = "Old"
	wednesdayDate              = "2027-01-06"
	wednesdaySlotStart         = "2027-01-06T11:00:00+01:00"
	minuteOfSlot               = time.Minute
	passedSlotClockAdvance     = 52*time.Hour + time.Minute
	inProgressSlotClockAdvance = 51*time.Hour + 30*time.Minute
)

type bookingView struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	SlotStart string `json:"slot_start"`
	Status    string `json:"status"`
}

type myBookingsView struct {
	Bookings []bookingView `json:"bookings"`
}

type daySlotView struct {
	Start      string `json:"start"`
	SeatsTaken int    `json:"seats_taken"`
}

type dayViewBody struct {
	Slots []daySlotView `json:"slots"`
}

func createRoomWith(t *testing.T, instance *harness.Instance, adminToken, name string, capacity int, hours map[string]any) roomView {
	t.Helper()
	var room roomView
	instance.CreateRoom(t, adminToken, harness.RoomBody(t, name, capacity, hours)).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room
}

func readRoom(t *testing.T, instance *harness.Instance, token string, roomID int64) roomView {
	t.Helper()
	var room roomView
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf("/rooms/%d", roomID), Authorization: harness.Bearer(token)}).RequireStatus(t, http.StatusOK).Decode(t, &room)
	return room
}

func signedInMember(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	instance.SignUp(t, email, memberPassword)
	return instance.SignIn(t, email, memberPassword)
}

func bookSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) bookingView {
	t.Helper()
	var booking bookingView
	instance.Book(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	return booking
}

func confirmedBookingsOf(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) int {
	t.Helper()
	var mine myBookingsView
	instance.MyBookings(t, token).RequireStatus(t, http.StatusOK).Decode(t, &mine)
	count := 0
	for _, booking := range mine.Bookings {
		if booking.RoomID == roomID && booking.SlotStart == slotStart && booking.Status == "confirmed" {
			count++
		}
	}
	return count
}

func mustParseTime(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return parsed
}

func TestEditReplacesTheWholeRoom(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, map[string]any{
		"monday":  map[string]int{"open": 8, "close": 20},
		"tuesday": map[string]int{"open": 8, "close": 20},
	})
	var edited roomView
	body := harness.RoomBody(t, bigHallName, 4, map[string]any{"tuesday": map[string]int{"open": 9, "close": 12}})
	instance.EditRoom(t, admin, hall.ID, body).RequireStatus(t, http.StatusOK).Decode(t, &edited)
	requireOnlyTuesdayOpen(t, edited)
	read := readRoom(t, instance, memberToken(t, instance), hall.ID)
	if !reflect.DeepEqual(read, edited) {
		t.Errorf("read back %+v, want the edited room %+v", read, edited)
	}
}

func requireOnlyTuesdayOpen(t *testing.T, room roomView) {
	t.Helper()
	if room.Name != bigHallName || room.Capacity != 4 {
		t.Errorf("name %q capacity %d, want %q and 4", room.Name, room.Capacity, bigHallName)
	}
	tuesday := room.OpeningHours["tuesday"]
	if tuesday == nil || tuesday.Open != 9 || tuesday.Close != 12 {
		t.Errorf("tuesday %+v, want 9 to 12", tuesday)
	}
	for day, hours := range room.OpeningHours {
		if day != "tuesday" && hours != nil {
			t.Errorf("%s is %+v, want null", day, hours)
		}
	}
	if len(room.OpeningHours) != 7 {
		t.Errorf("opening_hours holds %d weekdays, want 7", len(room.OpeningHours))
	}
}

func TestEditToOwnNameInAnotherCaseIsAccepted(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	var edited roomView
	instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, "HALL", 2, hallHours())).RequireStatus(t, http.StatusOK).Decode(t, &edited)
	if edited.Name != "HALL" {
		t.Errorf("name %q, want HALL", edited.Name)
	}
}

func TestEditToNameOfADeletedRoomIsAccepted(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	createRoomWith(t, instance, admin, hallName, 2, hallHours())
	shop := createRoomWith(t, instance, admin, shopName, 2, hallHours())
	old := createRoomWith(t, instance, admin, oldName, 2, hallHours())
	instance.DeleteRoom(t, admin, old.ID).RequireStatus(t, http.StatusNoContent)
	var edited roomView
	instance.EditRoom(t, admin, shop.ID, harness.RoomBody(t, "old", 2, hallHours())).RequireStatus(t, http.StatusOK).Decode(t, &edited)
	if edited.Name != "old" {
		t.Errorf("name %q, want old", edited.Name)
	}
}

func TestEditsThatLeaveNoCountedBookingAreAccepted(t *testing.T) {
	cases := []struct {
		name         string
		cancelFirst  bool
		clockAdvance time.Duration
	}{
		{name: "booking cancelled by its owner", cancelFirst: true},
		{name: "slot already passed", clockAdvance: passedSlotClockAdvance},
		{name: "slot in progress", clockAdvance: inProgressSlotClockAdvance},
	}
	edits := []struct {
		name             string
		capacity         int
		hours            map[string]any
		alsoBookedSecond bool
	}{
		{name: "cut to capacity 1", capacity: 1, hours: harness.AlwaysOpenHours(), alsoBookedSecond: true},
		{name: "hours closing the slot", capacity: 2, hours: map[string]any{"wednesday": map[string]int{"open": 8, "close": 10}}},
	}
	for _, edit := range edits {
		for _, bookingCase := range cases {
			t.Run(edit.name+", "+bookingCase.name, func(t *testing.T) {
				instance := harness.Start(t, harness.Options{})
				admin := instance.AdminToken(t)
				room := createRoomWith(t, instance, admin, hallName, 2, harness.AlwaysOpenHours())
				first := signedInMember(t, instance, "first@example.test")
				second := signedInMember(t, instance, "second@example.test")
				firstBooking := bookSlot(t, instance, first, room.ID, wednesdaySlotStart)
				if edit.alsoBookedSecond {
					bookSlot(t, instance, second, room.ID, wednesdaySlotStart)
				}
				if bookingCase.cancelFirst {
					instance.CancelBooking(t, first, firstBooking.ID).RequireStatus(t, http.StatusOK)
				}
				instance.Clock.Advance(bookingCase.clockAdvance)
				instance.EditRoom(t, instance.AdminToken(t), room.ID, harness.RoomBody(t, hallName, edit.capacity, edit.hours)).RequireStatus(t, http.StatusOK)
			})
		}
	}
}

func TestCapacityIncreasePromotesWaitersInLineOrder(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 1, harness.AlwaysOpenHours())
	annex := createRoomWith(t, instance, admin, "Annex", 5, harness.AlwaysOpenHours())
	booker := signedInMember(t, instance, "booker@example.test")
	waiters := []string{
		signedInMember(t, instance, "b@example.test"),
		signedInMember(t, instance, "c@example.test"),
		signedInMember(t, instance, "d@example.test"),
	}
	bookSlot(t, instance, booker, hall.ID, wednesdaySlotStart)
	for _, waiter := range waiters {
		instance.JoinWaitlist(t, waiter, hall.ID, wednesdaySlotStart).RequireStatus(t, http.StatusCreated)
		instance.Clock.Advance(minuteOfSlot)
	}
	bookSlot(t, instance, waiters[1], annex.ID, wednesdaySlotStart)
	instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, hallName, 3, harness.AlwaysOpenHours())).RequireStatus(t, http.StatusOK)
	slot := mustParseTime(t, wednesdaySlotStart)
	if got := confirmedBookingsOf(t, instance, waiters[0], hall.ID, wednesdaySlotStart); got != 1 {
		t.Errorf("first waiter holds %d confirmed bookings, want 1", got)
	}
	if got := confirmedBookingsOf(t, instance, waiters[1], hall.ID, wednesdaySlotStart); got != 0 {
		t.Errorf("skipped waiter holds %d confirmed bookings in the hall, want 0", got)
	}
	if got := confirmedBookingsOf(t, instance, waiters[2], hall.ID, wednesdaySlotStart); got != 1 {
		t.Errorf("last waiter holds %d confirmed bookings, want 1", got)
	}
	statuses := instance.WaitlistStatusesAt(t, hall.ID, slot)
	if want := []string{"promoted", "skipped", "promoted"}; !reflect.DeepEqual(statuses, want) {
		t.Errorf("waitlist statuses %v, want %v", statuses, want)
	}
	requireSeatsTakenAt(t, instance, admin, hall.ID, wednesdaySlotStart, 3)
}

func requireSeatsTakenAt(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string, want int) {
	t.Helper()
	var view dayViewBody
	instance.DayView(t, token, roomID, wednesdayDate).RequireStatus(t, http.StatusOK).Decode(t, &view)
	for _, slot := range view.Slots {
		if slot.Start == slotStart {
			if slot.SeatsTaken != want {
				t.Errorf("seats taken at %s %d, want %d", slotStart, slot.SeatsTaken, want)
			}
			return
		}
	}
	t.Errorf("day view has no slot starting %s", slotStart)
}

func TestEditKeepingCapacityPromotesNobody(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 1, harness.AlwaysOpenHours())
	booker := signedInMember(t, instance, "booker@example.test")
	waiter := signedInMember(t, instance, "waiter@example.test")
	bookSlot(t, instance, booker, hall.ID, wednesdaySlotStart)
	instance.JoinWaitlist(t, waiter, hall.ID, wednesdaySlotStart).RequireStatus(t, http.StatusCreated)
	instance.EditRoom(t, admin, hall.ID, harness.RoomBody(t, bigHallName, 1, harness.AlwaysOpenHours())).RequireStatus(t, http.StatusOK)
	if got := confirmedBookingsOf(t, instance, waiter, hall.ID, wednesdaySlotStart); got != 0 {
		t.Errorf("waiter holds %d confirmed bookings, want 0", got)
	}
	statuses := instance.WaitlistStatusesAt(t, hall.ID, mustParseTime(t, wednesdaySlotStart))
	if want := []string{"waiting"}; !reflect.DeepEqual(statuses, want) {
		t.Errorf("waitlist statuses %v, want %v", statuses, want)
	}
}
