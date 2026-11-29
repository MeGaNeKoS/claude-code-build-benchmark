package export

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"roombooking/tests/testapp"
)

const (
	roomsPath    = "/v1/rooms"
	bookingsPath = "/v1/bookings"
	waitlistPath = "/v1/waitlist"
	exportPath   = "/v1/admin/bookings.csv"
	startField   = "start"
	roomIDField  = "room_id"
	openHour     = 8
	closeHour    = 18
	exportHeader = "booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at"

	validationCode   = "validation_failed"
	roomNotFoundCode = "room_not_found"
	adminOnlyCode    = "admin_only"
	authRequiredCode = "authorization_required"
)

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

type reply struct {
	status int
	header http.Header
	body   []byte
}

type problemReply struct {
	Code   string       `json:"code"`
	Errors []fieldError `json:"errors"`
}

type fieldError struct {
	Field string `json:"field"`
}

func send(t testing.TB, method, target, token string, body []byte) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), method, target, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build %s %s: %v", method, target, err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send %s %s: %v", method, target, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return reply{status: response.StatusCode, header: response.Header, body: got}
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

func createRoom(t testing.TB, baseURL, admin, name string, capacity int) int64 {
	t.Helper()
	body := marshal(t, map[string]any{"name": name, "capacity": capacity, "opening_hours": hoursEveryDay(openHour, closeHour)})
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

func deleteRoom(t testing.TB, baseURL, admin string, roomID int64) {
	t.Helper()
	got := send(t, http.MethodDelete, baseURL+roomsPath+"/"+strconv.FormatInt(roomID, 10), admin, nil)
	if got.status != http.StatusNoContent {
		t.Fatalf("delete room %d: status = %d, want %d; body %s", roomID, got.status, http.StatusNoContent, got.body)
	}
}

func bookingOf(t testing.TB, baseURL, token string, roomID int64, start string) int64 {
	t.Helper()
	body := marshal(t, map[string]any{roomIDField: roomID, startField: start})
	got := send(t, http.MethodPost, baseURL+bookingsPath, token, body)
	if got.status != http.StatusCreated {
		t.Fatalf("book room %d at %s: status = %d, want %d; body %s", roomID, start, got.status, http.StatusCreated, got.body)
	}
	var booked struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(got.body, &booked); err != nil {
		t.Fatalf("decode booking from %s: %v", got.body, err)
	}
	return booked.ID
}

func cancelBooking(t testing.TB, baseURL, token string, bookingID int64) {
	t.Helper()
	got := send(t, http.MethodPost, baseURL+bookingsPath+"/"+strconv.FormatInt(bookingID, 10)+"/cancel", token, nil)
	if got.status != http.StatusOK {
		t.Fatalf("cancel booking %d: status = %d, want %d; body %s", bookingID, got.status, http.StatusOK, got.body)
	}
}

func joinWaitlist(t testing.TB, baseURL, token string, roomID int64, start string) {
	t.Helper()
	body := marshal(t, map[string]any{roomIDField: roomID, startField: start})
	got := send(t, http.MethodPost, baseURL+waitlistPath, token, body)
	if got.status != http.StatusCreated {
		t.Fatalf("join waitlist room %d at %s: status = %d, want %d; body %s", roomID, start, got.status, http.StatusCreated, got.body)
	}
}

func exportQuery(from, to string) string {
	values := url.Values{}
	values.Set("from", from)
	values.Set("to", to)
	return values.Encode()
}

func getExport(t testing.TB, baseURL, token, query string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+exportPath+"?"+query, token, nil)
}

func readRows(t testing.TB, body []byte) [][]string {
	t.Helper()
	rows, err := csv.NewReader(bytes.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("read csv from %q: %v", body, err)
	}
	return rows
}

func decodeProblem(t testing.TB, got reply) problemReply {
	t.Helper()
	var problem problemReply
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem from %s: %v", got.body, err)
	}
	return problem
}

func startExport(t testing.TB, options testapp.Options) (*testapp.Program, string, string) {
	t.Helper()
	program := testapp.New(t, options)
	baseURL := program.Server.URL
	return program, baseURL, testapp.AdminToken(t, baseURL)
}
