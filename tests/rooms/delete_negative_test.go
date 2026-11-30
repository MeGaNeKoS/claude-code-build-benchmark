package rooms_test

import (
	"fmt"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"roombooking/tests/harness"
)

const (
	roomHasFutureBookingsCode = "room_has_future_bookings"
	raceDeleteRoomNameFormat  = "Delete race %d"
	raceDeleteMemberEmailFmt  = "racer%d@example.test"
)

type deleteRaceOutcome struct {
	deletion harness.Response
	booking  harness.Response
	err      error
}

func TestDeletedRoomAnswersNotFoundOnEveryRoute(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	room := createRoomWith(t, instance, admin, hallName, 2, harness.AlwaysOpenHours())
	instance.DeleteRoom(t, admin, room.ID).RequireStatus(t, http.StatusNoContent)
	rows := []struct {
		name string
		call func() harness.Response
	}{
		{name: "GET room", call: func() harness.Response {
			return instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf("/rooms/%d", room.ID), Authorization: harness.Bearer(member)})
		}},
		{name: "GET day view", call: func() harness.Response {
			return instance.DayView(t, member, room.ID, wednesdayDate)
		}},
		{name: "PUT room", call: func() harness.Response {
			return instance.EditRoom(t, admin, room.ID, harness.RoomBody(t, hallName, 2, harness.AlwaysOpenHours()))
		}},
		{name: "DELETE room again", call: func() harness.Response {
			return instance.DeleteRoom(t, admin, room.ID)
		}},
		{name: "POST booking", call: func() harness.Response {
			return instance.Book(t, member, room.ID, wednesdaySlotStart)
		}},
		{name: "POST waitlist entry", call: func() harness.Response {
			return instance.JoinWaitlist(t, member, room.ID, wednesdaySlotStart)
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			row.call().RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
}

func TestDeleteRefusedWhileAFutureBookingIsConfirmed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := signedInMember(t, instance, "member@example.test")
	room := createRoomWith(t, instance, admin, hallName, 2, harness.AlwaysOpenHours())
	booking := bookSlot(t, instance, member, room.ID, wednesdaySlotStart)
	before := readRoom(t, instance, member, room.ID)
	instance.DeleteRoom(t, admin, room.ID).RequireProblem(t, http.StatusConflict, roomHasFutureBookingsCode)
	if after := readRoom(t, instance, member, room.ID); !reflect.DeepEqual(after, before) {
		t.Errorf("room reads %+v after the refusal, want %+v", after, before)
	}
	instance.CancelBooking(t, member, booking.ID).RequireStatus(t, http.StatusOK)
	instance.DeleteRoom(t, admin, room.ID).RequireStatus(t, http.StatusNoContent)
}

func TestDeleteRequiresAnAdmin(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	member := memberToken(t, instance)
	live := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	gone := createRoomWith(t, instance, admin, oldName, 2, hallHours())
	instance.DeleteRoom(t, admin, gone.ID).RequireStatus(t, http.StatusNoContent)
	rows := []struct {
		name          string
		authorization string
		roomID        int64
		status        int
		code          string
	}{
		{name: "member on a live room", authorization: harness.Bearer(member), roomID: live.ID, status: http.StatusForbidden, code: forbiddenCode},
		{name: "no token on a live room", authorization: "", roomID: live.ID, status: http.StatusUnauthorized, code: unauthenticatedCode},
		{name: "member on a deleted room", authorization: harness.Bearer(member), roomID: gone.ID, status: http.StatusForbidden, code: forbiddenCode},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodDelete, Path: fmt.Sprintf("/rooms/%d", row.roomID), Authorization: row.authorization}).RequireProblem(t, row.status, row.code)
		})
	}
}

func TestDeleteOfUnknownIDIsNotFoundAndPatchIsNotAllowed(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	for _, path := range []string{"/rooms/999", "/rooms/0", "/rooms/-1", "/rooms/abc"} {
		t.Run("DELETE "+path, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodDelete, Path: path, Authorization: harness.Bearer(admin)}).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
	t.Run("PATCH room", func(t *testing.T) {
		response := instance.Do(t, harness.Request{Method: http.MethodPatch, Path: fmt.Sprintf("/rooms/%d", hall.ID), Authorization: harness.Bearer(admin)})
		response.RequireProblem(t, http.StatusMethodNotAllowed, editNotAllowedCode)
		if allow := response.Header.Get("Allow"); allow != roomAllowHeader {
			t.Errorf("Allow %q, want %q", allow, roomAllowHeader)
		}
	})
}

func TestDeleteRacingAMemberBookingNeverLeavesAConfirmedBookingInADeletedRoom(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	for round := range raceRounds {
		name := fmt.Sprintf(raceDeleteRoomNameFormat, round)
		room := createRoomWith(t, instance, admin, name, 2, harness.AlwaysOpenHours())
		member := signedInMember(t, instance, fmt.Sprintf(raceDeleteMemberEmailFmt, round))
		outcome := raceDeleteAgainstBooking(t, instance, admin, member, room.ID)
		requireDeleteRaceOutcome(t, instance, admin, room, name, outcome)
	}
}

func raceDeleteAgainstBooking(t *testing.T, instance *harness.Instance, admin, member string, roomID int64) deleteRaceOutcome {
	t.Helper()
	deleteCall := harness.Request{Method: http.MethodDelete, Path: fmt.Sprintf("/rooms/%d", roomID), Authorization: harness.Bearer(admin)}
	bookCall := harness.BookingRequest(t, member, roomID, wednesdaySlotStart)
	var outcome deleteRaceOutcome
	var attempts sync.WaitGroup
	attempts.Go(func() {
		deletion, err := instance.TryDo(deleteCall)
		outcome.deletion = deletion
		outcome.err = err
	})
	attempts.Go(func() {
		booking, err := instance.TryDo(bookCall)
		outcome.booking = booking
		if err != nil && outcome.err == nil {
			outcome.err = err
		}
	})
	attempts.Wait()
	if outcome.err != nil {
		t.Fatalf("race requests failed: %v", outcome.err)
	}
	return outcome
}

func requireDeleteRaceOutcome(t *testing.T, instance *harness.Instance, admin string, room roomView, name string, outcome deleteRaceOutcome) {
	t.Helper()
	deletionStatus, bookingStatus := outcome.deletion.Status, outcome.booking.Status
	listed := countRoomsNamed(t, instance, harness.Bearer(admin), name)
	switch {
	case deletionStatus == http.StatusNoContent && bookingStatus == http.StatusNotFound:
		if code := outcome.booking.Problem(t).Code; code != roomNotFoundCode {
			t.Errorf("booking refused with %q, want %q", code, roomNotFoundCode)
		}
		if confirmed := instance.ConfirmedBookingsAt(t, room.ID, mustParseTime(t, wednesdaySlotStart)); confirmed != 0 {
			t.Errorf("deleted room holds %d confirmed bookings, want 0", confirmed)
		}
		if listed != 0 {
			t.Errorf("deleted room is listed %d times, want 0", listed)
		}
	case deletionStatus == http.StatusConflict && bookingStatus == http.StatusCreated:
		if code := outcome.deletion.Problem(t).Code; code != roomHasFutureBookingsCode {
			t.Errorf("delete refused with %q, want %q", code, roomHasFutureBookingsCode)
		}
		if listed != 1 {
			t.Errorf("room is listed %d times after the refused delete, want 1", listed)
		}
	default:
		t.Errorf("delete status %d with booking status %d, want delete 204 with booking 404, or booking 201 with delete 409", deletionStatus, bookingStatus)
	}
}
