package waitlist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"

	"roombooking/infrastructure/sqlite"
	"roombooking/tests/testapp"
)

const (
	roomsPath         = "/v1/rooms"
	bookingsPath      = "/v1/bookings"
	waitlistPath      = "/v1/waitlist"
	ownWaitlistPath   = "/v1/me/waitlist"
	roomIDField       = "room_id"
	startField        = "start"
	holderEmail       = "holder@example.com"
	openHour          = 8
	closeHour         = 18
	slotStart         = "2026-01-02T10:00:00Z"
	slotEnd           = "2026-01-02T11:00:00Z"
	laterSlotStart    = "2026-01-02T11:00:00Z"
	sameDaySlotStart  = "2026-01-01T10:00:00Z"
	sameDayLaterStart = "2026-01-01T11:00:00Z"
	joinedAtInstant   = "2026-01-01T09:00:00Z"
	validationCode    = "validation_failed"
	roomNotFoundCode  = "room_not_found"
	slotStartedCode   = "slot_started"
	authorizationCode = "authorization_required"
	alreadyBookedCode = "already_booked_this_hour"
	slotHasFreeCode   = "slot_has_free_seats"
	alreadyWaitlisted = "already_waitlisted"
	startNotOnTheHour = "start_not_on_the_hour"
	beyondWindowCode  = "beyond_booking_window"
	outsideHoursCode  = "outside_opening_hours"
)

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

type reply struct {
	status int
	body   []byte
}

type problemReply struct {
	Code   string       `json:"code"`
	Errors []fieldError `json:"errors"`
}

type fieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

type joinedReply struct {
	RoomID   int64  `json:"room_id"`
	Start    string `json:"start"`
	End      string `json:"end"`
	JoinedAt string `json:"joined_at"`
}

type ownWaitlistReply struct {
	Entries []ownEntryReply `json:"entries"`
}

type ownEntryReply struct {
	RoomID   int64  `json:"room_id"`
	RoomName string `json:"room_name"`
	Start    string `json:"start"`
	End      string `json:"end"`
	JoinedAt string `json:"joined_at"`
}

func send(t testing.TB, method, url, token string, body []byte) reply {
	t.Helper()
	got, err := trySend(method, url, token, body)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return got
}

func trySend(method, url, token string, body []byte) (reply, error) {
	request, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(body))
	if err != nil {
		return reply{}, fmt.Errorf("build %s %s: %w", method, url, err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return reply{}, fmt.Errorf("send %s %s: %w", method, url, err)
	}
	got, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	return reply{status: response.StatusCode, body: got}, errors.Join(readErr, closeErr)
}

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	return encoded
}

func hoursEveryDay(open, closing int) map[string]any {
	hours := make(map[string]any, len(weekdays))
	for _, day := range weekdays {
		hours[day] = map[string]int{"open": open, "close": closing}
	}
	return hours
}

func hoursWithClosedDay(open, closing int, closedDay string) map[string]any {
	hours := hoursEveryDay(open, closing)
	hours[closedDay] = nil
	return hours
}

func createRoom(t testing.TB, baseURL, admin, name string, capacity int, hours map[string]any) int64 {
	t.Helper()
	body := marshal(t, map[string]any{"name": name, "capacity": capacity, "opening_hours": hours})
	got := send(t, http.MethodPost, baseURL+roomsPath, admin, body)
	if got.status != http.StatusCreated {
		t.Fatalf("create room %s: status = %d, want %d; body %s", name, got.status, http.StatusCreated, got.body)
	}
	var room struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(got.body, &room); err != nil {
		t.Fatalf("decode room from %s: %v", got.body, err)
	}
	return room.ID
}

func bookingBody(roomID int64, start string) map[string]any {
	return map[string]any{roomIDField: roomID, startField: start}
}

func bookSeat(t testing.TB, baseURL, token string, roomID int64, start string) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+bookingsPath, token, marshal(t, bookingBody(roomID, start)))
}

func fillSeat(t testing.TB, baseURL string, roomID int64, start, holderEmail string) {
	t.Helper()
	holder := testapp.MemberToken(t, baseURL, holderEmail)
	if got := bookSeat(t, baseURL, holder, roomID, start); got.status != http.StatusCreated {
		t.Fatalf("fill seat in room %d at %s: status = %d, want %d; body %s", roomID, start, got.status, http.StatusCreated, got.body)
	}
}

func joinWaitlist(t testing.TB, baseURL, token string, body []byte) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+waitlistPath, token, body)
}

func joinWaitlistFor(t testing.TB, baseURL, token string, roomID int64, start string) reply {
	t.Helper()
	return joinWaitlist(t, baseURL, token, marshal(t, bookingBody(roomID, start)))
}

func listOwnWaitlist(t testing.TB, baseURL, token string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+ownWaitlistPath, token, nil)
}

func decodeJoined(t testing.TB, got reply) joinedReply {
	t.Helper()
	var joined joinedReply
	if err := json.Unmarshal(got.body, &joined); err != nil {
		t.Fatalf("decode waitlist entry from %s: %v", got.body, err)
	}
	return joined
}

func decodeOwnWaitlist(t testing.TB, got reply) ownWaitlistReply {
	t.Helper()
	var listed ownWaitlistReply
	if err := json.Unmarshal(got.body, &listed); err != nil {
		t.Fatalf("decode own waitlist from %s: %v", got.body, err)
	}
	return listed
}

func fieldNames(problem problemReply) []string {
	names := make([]string, 0, len(problem.Errors))
	for _, entry := range problem.Errors {
		names = append(names, entry.Field)
	}
	return names
}

func decodeProblem(t testing.TB, got reply) problemReply {
	t.Helper()
	var problem problemReply
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem from %s: %v", got.body, err)
	}
	return problem
}

func requireProblem(t testing.TB, got reply, wantStatus int, wantCode string) {
	t.Helper()
	if got.status != wantStatus {
		t.Fatalf("status = %d, want %d; body %s", got.status, wantStatus, got.body)
	}
	if code := decodeProblem(t, got).Code; code != wantCode {
		t.Errorf("problem code = %q, want %q", code, wantCode)
	}
}

func softDeleteRoom(t testing.TB, program *testapp.Program, roomID int64) {
	t.Helper()
	database, err := sqlite.Open(context.Background(), program.DatabasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", program.DatabasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	statement := `UPDATE rooms SET deleted_at = ? WHERE id = ?`
	if _, err := database.ExecContext(context.Background(), statement, program.Clock.Now().Unix(), roomID); err != nil {
		t.Fatalf("soft delete room %d: %v", roomID, err)
	}
}

type ownBookingsReply struct {
	Bookings []ownBookingReply `json:"bookings"`
}

type ownBookingReply struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	Start     string `json:"start"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type dayViewReply struct {
	Slots []daySlotReply `json:"slots"`
}

type daySlotReply struct {
	Start string `json:"start"`
	Taken int    `json:"taken"`
}

func listOwnBookings(t testing.TB, baseURL, token string) ownBookingsReply {
	t.Helper()
	got := send(t, http.MethodGet, baseURL+"/v1/me/bookings", token, nil)
	if got.status != http.StatusOK {
		t.Fatalf("list own bookings: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	var listed ownBookingsReply
	if err := json.Unmarshal(got.body, &listed); err != nil {
		t.Fatalf("decode own bookings from %s: %v", got.body, err)
	}
	return listed
}

func bookingOf(t testing.TB, baseURL, token string, roomID int64, start string) int64 {
	t.Helper()
	got := bookSeat(t, baseURL, token, roomID, start)
	if got.status != http.StatusCreated {
		t.Fatalf("book room %d at %s: status = %d, want %d; body %s", roomID, start, got.status, http.StatusCreated, got.body)
	}
	return decodeBooking(t, got).ID
}

func decodeBooking(t testing.TB, got reply) bookingReply {
	t.Helper()
	var booked bookingReply
	if err := json.Unmarshal(got.body, &booked); err != nil {
		t.Fatalf("decode booking from %s: %v", got.body, err)
	}
	return booked
}

type bookingReply struct {
	ID int64 `json:"id"`
}

func cancelBooking(t testing.TB, baseURL, token string, bookingID int64) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+bookingsPath+"/"+strconv.FormatInt(bookingID, 10)+"/cancel", token, nil)
}

func rescheduleBooking(t testing.TB, baseURL, token string, bookingID, roomID int64, start string) reply {
	t.Helper()
	body := marshal(t, bookingBody(roomID, start))
	return send(t, http.MethodPost, baseURL+bookingsPath+"/"+strconv.FormatInt(bookingID, 10)+"/reschedule", token, body)
}

func takenAt(t testing.TB, baseURL, token string, roomID int64, date, start string) int {
	t.Helper()
	got := send(t, http.MethodGet, baseURL+roomsPath+"/"+strconv.FormatInt(roomID, 10)+"/days/"+date, token, nil)
	if got.status != http.StatusOK {
		t.Fatalf("day view %s: status = %d, want %d; body %s", date, got.status, http.StatusOK, got.body)
	}
	var view dayViewReply
	if err := json.Unmarshal(got.body, &view); err != nil {
		t.Fatalf("decode day view from %s: %v", got.body, err)
	}
	for _, slot := range view.Slots {
		if slot.Start == start {
			return slot.Taken
		}
	}
	t.Fatalf("day view %s has no slot starting %s", date, start)
	return 0
}

func startedProgram(t testing.TB, options testapp.Options) (*testapp.Program, string, string) {
	t.Helper()
	program := testapp.New(t, options)
	baseURL := program.Server.URL
	return program, baseURL, testapp.AdminToken(t, baseURL)
}
