package bookings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"roombooking/infrastructure/sqlite"
	"roombooking/tests/testapp"
)

const (
	roomsPath              = "/v1/rooms"
	bookingsPath           = "/v1/bookings"
	ownBookingsPath        = "/v1/me/bookings"
	roomIDField            = "room_id"
	startField             = "start"
	openHour               = 8
	closeHour              = 18
	fullDayClose           = 24
	slotStart              = "2026-01-02T10:00:00Z"
	createdOutcome         = "created"
	newYorkZone            = "America/New_York"
	validationCode         = "validation_failed"
	slotFullCode           = "slot_full"
	alreadyBookedCode      = "already_booked_this_hour"
	roomNotFoundCode       = "room_not_found"
	authorizationCode      = "authorization_required"
	bookingStatusKept      = "confirmed"
	bookingStatusCancelled = "cancelled"
	unauthorizedStatus     = http.StatusUnauthorized
)

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

type reply struct {
	status int
	body   []byte
}

type bookingReply struct {
	ID          int64   `json:"id"`
	RoomID      int64   `json:"room_id"`
	Start       string  `json:"start"`
	End         string  `json:"end"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CancelledAt *string `json:"cancelled_at"`
}

type roomReply struct {
	ID int64 `json:"id"`
}

type problemReply struct {
	Code   string       `json:"code"`
	Errors []fieldError `json:"errors"`
}

type fieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

type concurrentRequest struct {
	token string
	path  string
	body  []byte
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

func send(t testing.TB, method, url, token string, body []byte) reply {
	t.Helper()
	got, err := trySend(method, url, token, body)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return got
}

func bookRoom(t testing.TB, baseURL, token string, roomID int64, start string) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+bookingsPath, token, marshal(t, bookingBody(roomID, start)))
}

func bookingBody(roomID int64, start string) map[string]any {
	return map[string]any{roomIDField: roomID, startField: start}
}

func createRoom(t testing.TB, baseURL, admin, name string, capacity int, hours map[string]any) int64 {
	t.Helper()
	body := marshal(t, map[string]any{"name": name, "capacity": capacity, "opening_hours": hours})
	got := send(t, http.MethodPost, baseURL+roomsPath, admin, body)
	if got.status != http.StatusCreated {
		t.Fatalf("create room %s: status = %d, want %d; body %s", name, got.status, http.StatusCreated, got.body)
	}
	var room roomReply
	if err := json.Unmarshal(got.body, &room); err != nil {
		t.Fatalf("decode room from %s: %v", got.body, err)
	}
	return room.ID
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

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	return encoded
}

func decodeBooking(t testing.TB, got reply) bookingReply {
	t.Helper()
	var booked bookingReply
	if err := json.Unmarshal(got.body, &booked); err != nil {
		t.Fatalf("decode booking from %s: %v", got.body, err)
	}
	return booked
}

func decodeProblem(t testing.TB, got reply) problemReply {
	t.Helper()
	var problem problemReply
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem from %s: %v", got.body, err)
	}
	return problem
}

func fieldNames(problem problemReply) []string {
	names := make([]string, 0, len(problem.Errors))
	for _, entry := range problem.Errors {
		names = append(names, entry.Field)
	}
	return names
}

func loadZone(t testing.TB, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load zone %s: %v", name, err)
	}
	return location
}

func bookTogether(t testing.TB, baseURL string, requests []concurrentRequest) []reply {
	t.Helper()
	replies := make([]reply, len(requests))
	errs := make([]error, len(requests))
	release := make(chan struct{})
	var wait sync.WaitGroup
	for index, request := range requests {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-release
			replies[index], errs[index] = trySend(http.MethodPost, baseURL+request.path, request.token, request.body)
		}()
	}
	close(release)
	wait.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("concurrent booking: %v", err)
		}
	}
	return replies
}

func outcomes(t testing.TB, replies []reply) map[string]int {
	t.Helper()
	counts := make(map[string]int)
	for _, got := range replies {
		if got.status == http.StatusCreated || got.status == http.StatusOK {
			counts[createdOutcome]++
			continue
		}
		counts[decodeProblem(t, got).Code]++
	}
	return counts
}

func countRows(t testing.TB, databasePath, query string, args ...any) int {
	t.Helper()
	database, err := sqlite.Open(context.Background(), databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	var count int
	if err := database.QueryRowContext(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count rows for %s: %v", query, err)
	}
	return count
}

func startedProgram(t testing.TB, options testapp.Options) (*testapp.Program, string, string) {
	t.Helper()
	program := testapp.New(t, options)
	baseURL := program.Server.URL
	return program, baseURL, testapp.AdminToken(t, baseURL)
}

type ownBookingsReply struct {
	Bookings []ownBookingReply `json:"bookings"`
}

type ownBookingReply struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	RoomName  string `json:"room_name"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func listOwnBookings(t testing.TB, baseURL, token string) ownBookingsReply {
	t.Helper()
	got := send(t, http.MethodGet, baseURL+ownBookingsPath, token, nil)
	if got.status != http.StatusOK {
		t.Fatalf("list own bookings: status = %d, want %d; body %s", got.status, http.StatusOK, got.body)
	}
	var listed ownBookingsReply
	if err := json.Unmarshal(got.body, &listed); err != nil {
		t.Fatalf("decode own bookings from %s: %v", got.body, err)
	}
	return listed
}

type dayViewReply struct {
	RoomID int64          `json:"room_id"`
	Date   string         `json:"date"`
	Slots  []daySlotReply `json:"slots"`
}

type daySlotReply struct {
	Start    string    `json:"start"`
	End      string    `json:"end"`
	Capacity int       `json:"capacity"`
	Taken    int       `json:"taken"`
	BookedBy *[]string `json:"booked_by"`
}

func dayPath(roomID int64, date string) string {
	return fmt.Sprintf("%s/%d/days/%s", roomsPath, roomID, date)
}

func getDay(t testing.TB, baseURL, token string, roomID int64, date string) dayViewReply {
	t.Helper()
	got := send(t, http.MethodGet, baseURL+dayPath(roomID, date), token, nil)
	if got.status != http.StatusOK {
		t.Fatalf("day view %s: status = %d, want %d; body %s", date, got.status, http.StatusOK, got.body)
	}
	var view dayViewReply
	if err := json.Unmarshal(got.body, &view); err != nil {
		t.Fatalf("decode day view from %s: %v", got.body, err)
	}
	return view
}

func bookingPath(bookingID int64) string {
	return fmt.Sprintf("%s/%d", bookingsPath, bookingID)
}

func cancelPath(bookingID int64) string {
	return bookingPath(bookingID) + "/cancel"
}

func cancelBooking(t testing.TB, baseURL, token string, bookingID int64) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+cancelPath(bookingID), token, nil)
}

func reschedulePath(bookingID int64) string {
	return bookingPath(bookingID) + "/reschedule"
}

func rescheduleBooking(t testing.TB, baseURL, token string, bookingID int64, body []byte) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+reschedulePath(bookingID), token, body)
}

func problemWithoutRequestMembers(t testing.TB, encoded []byte) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatalf("decode problem body %s: %v", encoded, err)
	}
	delete(body, "instance")
	delete(body, "request_id")
	return body
}

func seatsTakenAt(t testing.TB, baseURL, token string, roomID int64, date, start string) int {
	t.Helper()
	for _, slot := range getDay(t, baseURL, token, roomID, date).Slots {
		if slot.Start == start {
			return slot.Taken
		}
	}
	t.Fatalf("day view %s has no slot starting %s", date, start)
	return 0
}

func execStatement(t testing.TB, databasePath, statement string, args ...any) {
	t.Helper()
	database, err := sqlite.Open(context.Background(), databasePath)
	if err != nil {
		t.Fatalf("open database %s: %v", databasePath, err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	}()
	if _, err := database.ExecContext(context.Background(), statement, args...); err != nil {
		t.Fatalf("exec %s: %v", statement, err)
	}
}
