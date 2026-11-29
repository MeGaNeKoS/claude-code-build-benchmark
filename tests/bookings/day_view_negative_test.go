package bookings

import (
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/testapp"
)

func TestDayViewRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		path       func(t testing.TB, program *testapp.Program, baseURL, admin string) string
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{
			name: "date 2026-02-30 is not a calendar date",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return dayPath(createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(openHour, closeHour)), "2026-02-30")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{"date"},
		},
		{
			name: "date 2026-13-01 is not a calendar date",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return dayPath(createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(openHour, closeHour)), "2026-13-01")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{"date"},
		},
		{
			name: "date 20260101 has no separators",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return dayPath(createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(openHour, closeHour)), "20260101")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{"date"},
		},
		{
			name: "date today is a word",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return dayPath(createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(openHour, closeHour)), "today")
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   validationCode,
			wantFields: []string{"date"},
		},
		{
			name: "room does not exist",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return dayPath(999, "2026-01-02")
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
		{
			name: "room id is not numeric",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				return roomsPath + "/abc/days/2026-01-02"
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
		{
			name: "room is deleted",
			path: func(t testing.TB, program *testapp.Program, baseURL, admin string) string {
				roomID := createRoom(t, baseURL, admin, "Gone room", 3, hoursEveryDay(openHour, closeHour))
				execStatement(t, program.DatabasePath, "UPDATE rooms SET deleted_at = ? WHERE id = ?", program.Clock.Now().Unix(), roomID)
				return dayPath(roomID, "2026-01-02")
			},
			wantStatus: http.StatusNotFound,
			wantCode:   roomNotFoundCode,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			program, baseURL, admin := startedProgram(t, testapp.Options{})
			member := testapp.MemberToken(t, baseURL, "member@example.com")
			path := tc.path(t, program, baseURL, admin)

			got := send(t, http.MethodGet, baseURL+path, member, nil)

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

func TestDayViewNeedsAToken(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "Day room", 3, hoursEveryDay(openHour, closeHour))

	got := send(t, http.MethodGet, baseURL+dayPath(roomID, "2026-01-02"), "", nil)

	if got.status != unauthorizedStatus {
		t.Fatalf("status = %d, want %d; body %s", got.status, unauthorizedStatus, got.body)
	}
	if code := decodeProblem(t, got).Code; code != authorizationCode {
		t.Errorf("code = %q, want %q", code, authorizationCode)
	}
}
