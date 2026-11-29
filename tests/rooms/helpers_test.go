package rooms

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"roombooking/infrastructure/sqlite"
	"roombooking/tests/testapp"
)

const (
	roomsPath          = "/v1/rooms"
	bookingsPath       = "/v1/bookings"
	openHour           = 9
	closeHour          = 17
	nameField          = "name"
	capacityField      = "capacity"
	validationCode     = "validation_failed"
	requestInvalidCode = "request_invalid"
)

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

type reply struct {
	status int
	body   []byte
}

type hoursReply struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomReply struct {
	ID           int64                  `json:"id"`
	Name         string                 `json:"name"`
	Capacity     int                    `json:"capacity"`
	OpeningHours map[string]*hoursReply `json:"opening_hours"`
}

type roomListReply struct {
	Rooms []roomReply `json:"rooms"`
}

type problemReply struct {
	Code             string       `json:"code"`
	Errors           []fieldError `json:"errors"`
	AffectedBookings *int         `json:"affected_bookings"`
}

type bookingReply struct {
	ID int64 `json:"id"`
}

type fieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func send(t testing.TB, method, url, token string, body []byte) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build %s %s: %v", method, url, err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send %s %s: %v", method, url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response from %s %s: %v", method, url, err)
		}
	}()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response from %s %s: %v", method, url, err)
	}
	return reply{status: response.StatusCode, body: got}
}

func createRoom(t testing.TB, baseURL, token string, body []byte) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+roomsPath, token, body)
}

func listRooms(t testing.TB, baseURL, token string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+roomsPath, token, nil)
}

func getRoom(t testing.TB, baseURL, token, id string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+roomsPath+"/"+id, token, nil)
}

func roomFields(name string, capacity any, dayOverrides map[string]any) map[string]any {
	hours := make(map[string]any, len(weekdays))
	for _, day := range weekdays {
		hours[day] = map[string]int{"open": openHour, "close": closeHour}
	}
	for day, value := range dayOverrides {
		hours[day] = value
	}
	return map[string]any{"name": name, "capacity": capacity, "opening_hours": hours}
}

func roomBody(t testing.TB, name string, capacity any, dayOverrides map[string]any) []byte {
	t.Helper()
	return marshal(t, roomFields(name, capacity, dayOverrides))
}

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	return encoded
}

func decodeRoom(t testing.TB, got reply) roomReply {
	t.Helper()
	var room roomReply
	if err := json.Unmarshal(got.body, &room); err != nil {
		t.Fatalf("decode room from %s: %v", got.body, err)
	}
	return room
}

func decodeRooms(t testing.TB, got reply) []roomReply {
	t.Helper()
	var list roomListReply
	if err := json.Unmarshal(got.body, &list); err != nil {
		t.Fatalf("decode room list from %s: %v", got.body, err)
	}
	return list.Rooms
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

type ownBookingsReply struct {
	Bookings []ownBookingReply `json:"bookings"`
}

type ownBookingReply struct {
	ID       int64  `json:"id"`
	RoomID   int64  `json:"room_id"`
	RoomName string `json:"room_name"`
	Status   string `json:"status"`
}

func deleteRoom(t testing.TB, baseURL, token, id string) reply {
	t.Helper()
	return send(t, http.MethodDelete, baseURL+roomsPath+"/"+id, token, nil)
}

func bookedSlot(t testing.TB, baseURL, token string, roomID int64, start string) bookingReply {
	t.Helper()
	got := bookSlot(t, baseURL, token, roomID, start)
	if got.status != http.StatusCreated {
		t.Fatalf("book %s: status = %d, want %d; body %s", start, got.status, http.StatusCreated, got.body)
	}
	return decodeBooking(t, got)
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

func requireProblem(t testing.TB, got reply, wantStatus int, wantCode string) {
	t.Helper()
	if got.status != wantStatus {
		t.Fatalf("status = %d, want %d; body %s", got.status, wantStatus, got.body)
	}
	if code := decodeProblem(t, got).Code; code != wantCode {
		t.Errorf("problem code = %q, want %q", code, wantCode)
	}
}

func roomIDText(id int64) string {
	return strconv.FormatInt(id, 10)
}

func hoursEveryDay(open, closing int) map[string]any {
	hours := make(map[string]any, len(weekdays))
	for _, day := range weekdays {
		hours[day] = map[string]int{"open": open, "close": closing}
	}
	return hours
}

func putRoom(t testing.TB, baseURL, token, id string, body []byte) reply {
	t.Helper()
	return send(t, http.MethodPut, baseURL+roomsPath+"/"+id, token, body)
}

func bookSlot(t testing.TB, baseURL, token string, roomID int64, start string) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+bookingsPath, token, marshal(t, map[string]any{"room_id": roomID, "start": start}))
}

func decodeBooking(t testing.TB, got reply) bookingReply {
	t.Helper()
	var booked bookingReply
	if err := json.Unmarshal(got.body, &booked); err != nil {
		t.Fatalf("decode booking from %s: %v", got.body, err)
	}
	return booked
}

func cancelBooking(t testing.TB, baseURL, token string, bookingID int64) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+bookingsPath+"/"+strconv.FormatInt(bookingID, 10)+"/cancel", token, nil)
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
