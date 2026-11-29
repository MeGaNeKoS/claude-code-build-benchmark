package bookings

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"roombooking/tests/testapp"
)

const sameDaySlotStart = "2026-01-01T10:00:00Z"

func TestOwnBookingsRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		arrange  func(t testing.TB, program *testapp.Program, baseURL, admin, member string) int64
		wantList bool
	}{
		{
			name: "another person's booking",
			arrange: func(t testing.TB, program *testapp.Program, baseURL, admin, member string) int64 {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				other := testapp.MemberToken(t, baseURL, "other@example.com")
				return decodeBooking(t, bookRoom(t, baseURL, other, roomID, slotStart)).ID
			},
			wantList: false,
		},
		{
			name: "slot ended on the test clock",
			arrange: func(t testing.TB, program *testapp.Program, baseURL, admin, member string) int64 {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				booked := decodeBooking(t, bookRoom(t, baseURL, member, roomID, sameDaySlotStart))
				program.Clock.Set(time.Date(2026, time.January, 1, 11, 0, 0, 0, time.UTC))
				return booked.ID
			},
			wantList: false,
		},
		{
			name: "slot started but not ended",
			arrange: func(t testing.TB, program *testapp.Program, baseURL, admin, member string) int64 {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				booked := decodeBooking(t, bookRoom(t, baseURL, member, roomID, sameDaySlotStart))
				program.Clock.Set(time.Date(2026, time.January, 1, 10, 30, 0, 0, time.UTC))
				return booked.ID
			},
			wantList: true,
		},
		{
			name: "cancelled booking, status set to cancelled in the database file",
			arrange: func(t testing.TB, program *testapp.Program, baseURL, admin, member string) int64 {
				roomID := createRoom(t, baseURL, admin, "Board room", 4, hoursEveryDay(openHour, closeHour))
				booked := decodeBooking(t, bookRoom(t, baseURL, member, roomID, slotStart))
				execStatement(t, program.DatabasePath, "UPDATE bookings SET status = ? WHERE id = ?", "cancelled", booked.ID)
				return booked.ID
			},
			wantList: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			program, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			bookingID := tc.arrange(t, program, baseURL, admin, member)

			listed := listOwnBookings(t, baseURL, member)

			listedNow := slices.ContainsFunc(listed.Bookings, func(own ownBookingReply) bool { return own.ID == bookingID })
			if listedNow != tc.wantList {
				t.Errorf("listed = %v, want %v; bookings %+v", listedNow, tc.wantList, listed.Bookings)
			}
		})
	}
}

func TestOwnBookingsNeedAToken(t *testing.T) {
	t.Parallel()
	_, baseURL, _ := startedProgram(t, testapp.Options{})

	got := send(t, http.MethodGet, baseURL+ownBookingsPath, "", nil)

	if got.status != unauthorizedStatus {
		t.Fatalf("status = %d, want %d; body %s", got.status, unauthorizedStatus, got.body)
	}
	if code := decodeProblem(t, got).Code; code != authorizationCode {
		t.Errorf("code = %q, want %q", code, authorizationCode)
	}
}
