package harness

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const (
	bookingsPath                = "/bookings"
	myBookingsPath              = "/me/bookings"
	waitlistPath                = "/waitlist"
	dayViewPathFormat           = "/rooms/%d/days/%s"
	bookingCancelPathFormat     = "/bookings/%d/cancel"
	bookingReschedulePathFormat = "/bookings/%d/reschedule"
	waitlistStatusesAtSQL       = `SELECT status FROM waitlist_entries WHERE room_id = ? AND slot_start = ? ORDER BY id`
	confirmedBookingsAtSQL      = `SELECT COUNT(*) FROM bookings WHERE room_id = ? AND slot_start = ? AND status = 'confirmed'`
	bookingRowSQL               = `SELECT status, cancelled_at FROM bookings WHERE id = ?`
)

type bookingInput struct {
	RoomID    int64  `json:"room_id"`
	SlotStart string `json:"slot_start"`
}

func bookingBody(t *testing.T, roomID int64, slotStart string) string {
	t.Helper()
	return JSONBody(t, bookingInput{RoomID: roomID, SlotStart: slotStart})
}

func BookingRequest(t *testing.T, token string, roomID int64, slotStart string) Request {
	t.Helper()
	return Request{Method: http.MethodPost, Path: bookingsPath, Authorization: Bearer(token), Body: bookingBody(t, roomID, slotStart)}
}

func (i *Instance) Book(t *testing.T, token string, roomID int64, slotStart string) Response {
	t.Helper()
	return i.Do(t, BookingRequest(t, token, roomID, slotStart))
}

func (i *Instance) CancelBooking(t *testing.T, token string, bookingID int64) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodPost, Path: fmt.Sprintf(bookingCancelPathFormat, bookingID), Authorization: Bearer(token)})
}

func RescheduleRequest(t *testing.T, token string, bookingID int64, roomID int64, slotStart string) Request {
	t.Helper()
	return Request{Method: http.MethodPost, Path: fmt.Sprintf(bookingReschedulePathFormat, bookingID), Authorization: Bearer(token), Body: bookingBody(t, roomID, slotStart)}
}

func (i *Instance) Reschedule(t *testing.T, token string, bookingID int64, roomID int64, slotStart string) Response {
	t.Helper()
	return i.Do(t, RescheduleRequest(t, token, bookingID, roomID, slotStart))
}

func (i *Instance) MyBookings(t *testing.T, token string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodGet, Path: myBookingsPath, Authorization: Bearer(token)})
}

func (i *Instance) JoinWaitlist(t *testing.T, token string, roomID int64, slotStart string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodPost, Path: waitlistPath, Authorization: Bearer(token), Body: bookingBody(t, roomID, slotStart)})
}

func (i *Instance) DayView(t *testing.T, token string, roomID int64, date string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodGet, Path: fmt.Sprintf(dayViewPathFormat, roomID, date), Authorization: Bearer(token)})
}

func (i *Instance) WaitlistStatusesAt(t *testing.T, roomID int64, slot time.Time) []string {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	rows, err := database.Query(waitlistStatusesAtSQL, roomID, slot.Unix())
	if err != nil {
		t.Fatalf("read waitlist statuses: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close waitlist rows: %v", err)
		}
	}()
	var statuses []string
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			t.Fatalf("scan waitlist status: %v", err)
		}
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate waitlist statuses: %v", err)
	}
	return statuses
}

func (i *Instance) ConfirmedBookingsAt(t *testing.T, roomID int64, slot time.Time) int {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	var count int
	if err := database.QueryRow(confirmedBookingsAtSQL, roomID, slot.Unix()).Scan(&count); err != nil {
		t.Fatalf("count confirmed bookings: %v", err)
	}
	return count
}

type BookingRow struct {
	Status      string
	CancelledAt *int64
}

func (i *Instance) BookingRowOf(t *testing.T, bookingID int64) BookingRow {
	t.Helper()
	database := openDatabase(t, i.DBPath)
	var row BookingRow
	var cancelledAt sql.NullInt64
	if err := database.QueryRow(bookingRowSQL, bookingID).Scan(&row.Status, &cancelledAt); err != nil {
		t.Fatalf("read booking %d row: %v", bookingID, err)
	}
	if cancelledAt.Valid {
		row.CancelledAt = &cancelledAt.Int64
	}
	return row
}

func openDatabase(t *testing.T, path string) *sql.DB {
	t.Helper()
	database, err := sql.Open(driverName, path)
	if err != nil {
		t.Fatalf("open database file: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database file: %v", err)
		}
	})
	return database
}
