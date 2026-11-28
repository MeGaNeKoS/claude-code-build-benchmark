package rest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"roombooking/services/accounts"
)

const (
	bookingsPath        = "/v1/bookings"
	myBookingsPath      = "/v1/me/bookings"
	secondMemberEmail   = "ben@example.com"
	roomHoursMonday     = `{"monday":{"open":8,"close":18}}`
	roomHoursEveryDay   = `{"monday":{"open":0,"close":24},"tuesday":{"open":0,"close":24},"wednesday":{"open":0,"close":24},"thursday":{"open":0,"close":24},"friday":{"open":0,"close":24},"saturday":{"open":0,"close":24},"sunday":{"open":0,"close":24}}`
	slotStartMonday1000 = "2026-11-30T10:00:00+02:00"
)

func createdRoomID(t *testing.T, rig roomsRig, token accounts.Token, name string, capacity int, hours string) string {
	t.Helper()
	recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, token, roomBody(name, capacity, hours))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create room %q status = %d, body %s", name, recorder.Code, recorder.Body.String())
	}
	return decodeObject(t, recorder.Body)["id"].(string)
}

func bookingBody(roomID, start string) string {
	return fmt.Sprintf(`{"room_id":%q,"start":%q}`, roomID, start)
}

func postBooking(rig roomsRig, token accounts.Token, body string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodPost, bookingsPath, token, body)
}

func mustBook(t *testing.T, rig roomsRig, token accounts.Token, roomID, start string) map[string]any {
	t.Helper()
	recorder := postBooking(rig, token, bookingBody(roomID, start))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("book %s status = %d, body %s", start, recorder.Code, recorder.Body.String())
	}
	return decodeObject(t, recorder.Body)
}

func dayViewRecorder(rig roomsRig, token accounts.Token, roomID, query string) *httptest.ResponseRecorder {
	return authorizedRequest(rig.handler, http.MethodGet, "/v1/rooms/"+roomID+"/slots?"+query, token, "")
}

func myBookingsRecorder(rig roomsRig, token accounts.Token, query string) *httptest.ResponseRecorder {
	path := myBookingsPath
	if query != "" {
		path += "?" + query
	}
	return authorizedRequest(rig.handler, http.MethodGet, path, token, "")
}

func listedBookings(t *testing.T, rig roomsRig, token accounts.Token) []map[string]any {
	t.Helper()
	recorder := myBookingsRecorder(rig, token, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("list bookings status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	var listed []map[string]any
	for _, entry := range decodeObject(t, recorder.Body)["bookings"].([]any) {
		listed = append(listed, entry.(map[string]any))
	}
	return listed
}

func decodeObject(t *testing.T, body io.Reader) map[string]any {
	t.Helper()
	var object map[string]any
	if err := json.NewDecoder(body).Decode(&object); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return object
}

func memberWithEmail(t *testing.T, rig roomsRig, email string) accounts.Token {
	t.Helper()
	mustSignUp(t, rig.handler, email, testPassword)
	return mustSignIn(t, rig.handler, email, testPassword)
}
