package export_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"roombooking/tests/harness"
)

const (
	memberPassword        = "correct-horse-battery-staple"
	atriumName            = "Atrium"
	boardName             = "Board"
	pairedRoomCapacity    = 2
	crowdedRoomCapacity   = 5
	officeOpenHour        = 8
	officeCloseHour       = 18
	mondayDate            = "2027-01-04"
	tuesdayDate           = "2027-01-05"
	fallBackDate          = "2027-10-31"
	dayBeforeFallBackDate = "2027-10-30"
	tuesdayNineSlot       = "2027-01-05T09:00:00+01:00"
	tuesdayTenSlot        = "2027-01-05T10:00:00+01:00"
	tuesdayElevenSlot     = "2027-01-05T11:00:00+01:00"
	tuesdayTenThirty      = "2027-01-05T10:30:00+01:00"
	headerRecordLength    = 8
	bookingIDColumn       = 0
	roomColumn            = 1
	slotStartColumn       = 2
	slotEndColumn         = 3
	emailColumn           = 4
	statusColumn          = 5
	createdAtColumn       = 6
	cancelledAtColumn     = 7
	fieldErrorIndex       = 0
	statusConfirmed       = "confirmed"
	statusCancelled       = "cancelled"
	forbiddenCode         = "forbidden"
	unauthenticatedCode   = "unauthenticated"
	invalidFieldCode      = "invalid_field"
	roomNotFoundCode      = "room_not_found"
	rangeTooLongCode      = "export_range_too_long"
	exportAllowHeader     = "GET, HEAD"
	exportContentType     = "text/csv; charset=utf-8"
)

var exportHeader = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

func officeHours() map[string]any {
	day := map[string]int{"open": officeOpenHour, "close": officeCloseHour}
	return map[string]any{"monday": day, "tuesday": day, "wednesday": day, "thursday": day, "friday": day}
}

func signedInMember(t *testing.T, instance *harness.Instance, email string) string {
	t.Helper()
	instance.SignUp(t, email, memberPassword)
	return instance.SignIn(t, email, memberPassword)
}

func createRoom(t *testing.T, instance *harness.Instance, name string, capacity int, hours map[string]any) int64 {
	t.Helper()
	var room struct {
		ID int64 `json:"id"`
	}
	instance.CreateRoom(t, instance.AdminToken(t), harness.RoomBody(t, name, capacity, hours)).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room.ID
}

func bookSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) int64 {
	t.Helper()
	var booking struct {
		ID int64 `json:"id"`
	}
	instance.Book(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated).Decode(t, &booking)
	return booking.ID
}

func joinSlot(t *testing.T, instance *harness.Instance, token string, roomID int64, slotStart string) {
	t.Helper()
	instance.JoinWaitlist(t, token, roomID, slotStart).RequireStatus(t, http.StatusCreated)
}

func rangeQuery(from, to string) url.Values {
	return url.Values{"from": {from}, "to": {to}}
}

func exportDay(t *testing.T, instance *harness.Instance, day string) [][]string {
	t.Helper()
	response := instance.ExportBookings(t, instance.AdminToken(t), rangeQuery(day, day))
	response.RequireStatus(t, http.StatusOK)
	return harness.ReadCSV(t, response.Body)
}

func recordOf(t *testing.T, records [][]string, bookingID int64) []string {
	t.Helper()
	wanted := strconv.FormatInt(bookingID, 10)
	for _, record := range records[1:] {
		if record[bookingIDColumn] == wanted {
			return record
		}
	}
	t.Fatalf("no record for booking %d in %v", bookingID, records)
	return nil
}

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
