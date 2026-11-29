package waitlist

import (
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/testapp"
)

func TestJoinWaitlistRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		prepare    func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte)
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{
			name: "start is not RFC 3339",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursEveryDay(openHour, closeHour))
				return member, marshal(t, bookingBody(roomID, "tomorrow at ten"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{startField},
		},
		{
			name: "room_id is missing",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				return member, marshal(t, map[string]any{startField: slotStart})
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{roomIDField},
		},
		{
			name: "start is not on the hour",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursEveryDay(openHour, closeHour))
				return member, marshal(t, bookingBody(roomID, "2026-01-02T10:30:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   startNotOnTheHour,
		},
		{
			name: "room does not exist",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				return member, marshal(t, bookingBody(999, slotStart))
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
		{
			name: "room is deleted",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Retired room", 1, hoursEveryDay(openHour, closeHour))
				softDeleteRoom(t, program, roomID)
				return member, marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
		{
			name: "slot has started",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursEveryDay(openHour, closeHour))
				return member, marshal(t, bookingBody(roomID, "2026-01-01T09:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   slotStartedCode,
		},
		{
			name: "slot is beyond the booking window",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursEveryDay(openHour, closeHour))
				return member, marshal(t, bookingBody(roomID, "2026-02-01T09:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   beyondWindowCode,
		},
		{
			name: "slot is before the room opens",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursEveryDay(openHour, closeHour))
				return member, marshal(t, bookingBody(roomID, "2026-01-02T07:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   outsideHoursCode,
		},
		{
			name: "slot is on a closed weekday",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Board room", 1, hoursWithClosedDay(openHour, closeHour, "friday"))
				return member, marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   outsideHoursCode,
		},
		{
			name: "person holds this hour in another room",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				baseURL := program.Server.URL
				fullRoom := createRoom(t, baseURL, admin, "Full room", 1, hoursEveryDay(openHour, closeHour))
				fillSeat(t, baseURL, fullRoom, slotStart, holderEmail)
				otherRoom := createRoom(t, baseURL, admin, "Other room", 4, hoursEveryDay(openHour, closeHour))
				if got := bookSeat(t, baseURL, member, otherRoom, slotStart); got.status != http.StatusCreated {
					t.Fatalf("setup booking: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
				return member, marshal(t, bookingBody(fullRoom, slotStart))
			},
			wantStatus: http.StatusConflict,
			wantCode:   alreadyBookedCode,
		},
		{
			name: "slot has a free seat",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "Two seats", 2, hoursEveryDay(openHour, closeHour))
				fillSeat(t, program.Server.URL, roomID, slotStart, holderEmail)
				return member, marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusConflict,
			wantCode:   slotHasFreeCode,
		},
		{
			name: "person already waits for this room and slot",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				baseURL := program.Server.URL
				roomID := createRoom(t, baseURL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))
				fillSeat(t, baseURL, roomID, slotStart, holderEmail)
				if got := joinWaitlistFor(t, baseURL, member, roomID, slotStart); got.status != http.StatusCreated {
					t.Fatalf("setup join: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
				return member, marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusConflict,
			wantCode:   alreadyWaitlisted,
		},
		{
			name: "no token",
			prepare: func(t testing.TB, program *testapp.Program, admin, member string) (string, []byte) {
				roomID := createRoom(t, program.Server.URL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))
				fillSeat(t, program.Server.URL, roomID, slotStart, holderEmail)
				return "", marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   authorizationCode,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			program, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			token, body := tc.prepare(t, program, admin, member)

			got := joinWaitlist(t, baseURL, token, body)

			if got.status != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			problem := decodeProblem(t, got)
			if problem.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", problem.Code, tc.wantCode)
			}
			if fields := fieldNames(problem); !slices.Equal(fields, tc.wantFields) {
				t.Errorf("error fields = %v, want %v", fields, tc.wantFields)
			}
		})
	}
}
