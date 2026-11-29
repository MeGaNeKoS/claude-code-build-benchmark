package bookings

import (
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/testapp"
)

func TestSameInstantInAnotherOffsetFillsTheSeat(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	first := testapp.MemberToken(t, baseURL, "first@example.com")
	second := testapp.MemberToken(t, baseURL, "second@example.com")
	roomID := createRoom(t, baseURL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))

	booked := bookRoom(t, baseURL, first, roomID, "2026-01-02T10:00:00+01:00")
	if booked.status != http.StatusCreated {
		t.Fatalf("first booking: status = %d, want %d; body %s", booked.status, http.StatusCreated, booked.body)
	}
	refused := bookRoom(t, baseURL, second, roomID, "2026-01-02T09:00:00Z")

	if refused.status != http.StatusConflict {
		t.Fatalf("same instant, other spelling: status = %d, want %d; body %s", refused.status, http.StatusConflict, refused.body)
	}
	if code := decodeProblem(t, refused).Code; code != slotFullCode {
		t.Errorf("code = %q, want %q", code, slotFullCode)
	}
}

func TestBookingRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		prepare    func(t testing.TB, baseURL, admin, member string) []byte
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{
			name: "start is not RFC 3339",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "tomorrow at ten"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{startField},
		},
		{
			name: "room_id is missing",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				return marshal(t, map[string]any{startField: slotStart})
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{roomIDField},
		},
		{
			name: "start is not on the hour",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "2026-01-02T10:30:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "start_not_on_the_hour",
		},
		{
			name: "room does not exist",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				return marshal(t, bookingBody(999, slotStart))
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
		{
			name: "start is the current instant",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "2026-01-01T09:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "slot_started",
		},
		{
			name: "start is beyond the booking window",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "2026-02-01T09:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "beyond_booking_window",
		},
		{
			name: "start before the room opens",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "2026-01-02T07:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "outside_opening_hours",
		},
		{
			name: "start at the hour the room closes",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				return marshal(t, bookingBody(roomID, "2026-01-02T18:00:00Z"))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "outside_opening_hours",
		},
		{
			name: "start on a closed weekday",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursWithClosedDay(openHour, closeHour, "friday"))
				return marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "outside_opening_hours",
		},
		{
			name: "person already holds this hour in another room",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				firstRoom := createRoom(t, baseURL, admin, "First room", 4, hoursEveryDay(openHour, closeHour))
				secondRoom := createRoom(t, baseURL, admin, "Second room", 4, hoursEveryDay(openHour, closeHour))
				if got := bookRoom(t, baseURL, member, firstRoom, slotStart); got.status != http.StatusCreated {
					t.Fatalf("setup booking: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
				return marshal(t, bookingBody(secondRoom, slotStart))
			},
			wantStatus: http.StatusConflict,
			wantCode:   alreadyBookedCode,
		},
		{
			name: "slot already holds its capacity",
			prepare: func(t testing.TB, baseURL, admin, member string) []byte {
				roomID := createRoom(t, baseURL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))
				other := testapp.MemberToken(t, baseURL, "other@example.com")
				if got := bookRoom(t, baseURL, other, roomID, slotStart); got.status != http.StatusCreated {
					t.Fatalf("setup booking: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
				}
				return marshal(t, bookingBody(roomID, slotStart))
			},
			wantStatus: http.StatusConflict,
			wantCode:   slotFullCode,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			body := tc.prepare(t, baseURL, admin, member)

			got := send(t, http.MethodPost, baseURL+bookingsPath, member, body)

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

func TestBookingNeedsAToken(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))

	got := send(t, http.MethodPost, baseURL+bookingsPath, "", marshal(t, bookingBody(roomID, slotStart)))

	if got.status != unauthorizedStatus {
		t.Fatalf("status = %d, want %d; body %s", got.status, unauthorizedStatus, got.body)
	}
	if code := decodeProblem(t, got).Code; code != authorizationCode {
		t.Errorf("code = %q, want %q", code, authorizationCode)
	}
}
