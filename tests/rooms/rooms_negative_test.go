package rooms

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"roombooking/tests/testapp"
)

const (
	adminOnlyCode      = "admin_only"
	roomNameTakenCode  = "room_name_taken"
	roomNotFoundCode   = "room_not_found"
	unauthorizedStatus = http.StatusUnauthorized
)

func TestMemberCannotCreateARoom(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")

	got := createRoom(t, baseURL, member, roomBody(t, "Board room", 8, nil))

	if got.status != http.StatusForbidden {
		t.Fatalf("member create room: status = %d, want %d; body %s", got.status, http.StatusForbidden, got.body)
	}
	if code := decodeProblem(t, got).Code; code != adminOnlyCode {
		t.Errorf("problem code = %q, want %q", code, adminOnlyCode)
	}
	if rooms := decodeRooms(t, listRooms(t, baseURL, admin)); len(rooms) != 0 {
		t.Errorf("rooms after refused create = %v, want none", roomNames(rooms))
	}
}

func TestRoomRoutesRefuseCallersWithoutAToken(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	cases := []struct {
		name string
		got  func(t *testing.T) reply
	}{
		{"list rooms", func(t *testing.T) reply { return listRooms(t, baseURL, "") }},
		{"get a room", func(t *testing.T) reply { return getRoom(t, baseURL, "", "1") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.got(t); got.status != unauthorizedStatus {
				t.Fatalf("status = %d, want %d; body %s", got.status, unauthorizedStatus, got.body)
			}
		})
	}
}

func TestRoomRulesRefuseBadFields(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	cases := []struct {
		name       string
		body       []byte
		wantFields []string
	}{
		{"name empty after trimming", roomBody(t, "   ", 10, nil), []string{nameField}},
		{"name of one hundred and one characters", roomBody(t, strings.Repeat("é", 101), 10, nil), []string{nameField}},
		{"capacity of zero", roomBody(t, "zero", 0, nil), []string{capacityField}},
		{"capacity of five hundred and one", roomBody(t, "too many", 501, nil), []string{capacityField}},
		{"capacity as a quoted number", roomBody(t, "quoted", "12", nil), []string{capacityField}},
		{"capacity with a fraction", roomBody(t, "fraction", 12.5, nil), []string{capacityField}},
		{"weekday missing", roomBodyWithoutDays(t, "missing friday", 10, nil, "friday"), []string{"opening_hours.friday"}},
		{"day missing open", roomBody(t, "no open", 10, map[string]any{
			"monday": map[string]int{"close": 17},
		}), []string{"opening_hours.monday"}},
		{"day missing close", roomBody(t, "no close", 10, map[string]any{
			"monday": map[string]int{"open": 9},
		}), []string{"opening_hours.monday"}},
		{"open below zero", roomBody(t, "early", 10, map[string]any{
			"monday": map[string]int{"open": -1, "close": 10},
		}), []string{"opening_hours.monday"}},
		{"open above twenty three", roomBody(t, "late", 10, map[string]any{
			"monday": map[string]int{"open": 24, "close": 24},
		}), []string{"opening_hours.monday"}},
		{"close below one", roomBody(t, "closes early", 10, map[string]any{
			"monday": map[string]int{"open": 0, "close": 0},
		}), []string{"opening_hours.monday"}},
		{"close above twenty four", roomBody(t, "closes late", 10, map[string]any{
			"monday": map[string]int{"open": 0, "close": 25},
		}), []string{"opening_hours.monday"}},
		{"open equal to close", roomBody(t, "no hours", 10, map[string]any{
			"monday": map[string]int{"open": 9, "close": 9},
		}), []string{"opening_hours.monday"}},
		{"several bad fields give one entry each", roomBodyWithoutDays(t, "", "abc", map[string]any{
			"tuesday": map[string]int{"close": 18},
		}, "monday"), []string{nameField, capacityField, "opening_hours.monday", "opening_hours.tuesday"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := createRoom(t, baseURL, admin, tc.body)
			if got.status != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusUnprocessableEntity, got.body)
			}
			problem := decodeProblem(t, got)
			if problem.Code != validationCode {
				t.Errorf("problem code = %q, want %q", problem.Code, validationCode)
			}
			if fields := fieldNames(problem); !reflect.DeepEqual(fields, tc.wantFields) {
				t.Errorf("error fields = %v, want %v", fields, tc.wantFields)
			}
		})
	}
}

func TestRoomRulesRefuseUnknownAndMalformedBodies(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	cases := []struct {
		name string
		body []byte
	}{
		{"unknown top level field", bodyWithField(t, "colour", "red")},
		{"unknown weekday key", bodyWithHoursDay(t, "funday", map[string]int{"open": 8, "close": 18})},
		{"unknown key inside a day", bodyWithHoursDay(t, "monday", map[string]int{"open": 8, "close": 18, "lunch": 1})},
		{"malformed json", []byte(`{"name":`)},
		{"body that is not an object", []byte(`[]`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := createRoom(t, baseURL, admin, tc.body)
			if got.status != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusBadRequest, got.body)
			}
			if code := decodeProblem(t, got).Code; code != requestInvalidCode {
				t.Errorf("problem code = %q, want %q", code, requestInvalidCode)
			}
		})
	}
}

func TestRoomNameIsTakenIgnoringCaseAndSpaces(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	createRoom(t, baseURL, admin, roomBody(t, "A room", 4, nil))

	got := createRoom(t, baseURL, admin, roomBody(t, " a ROOM ", 4, nil))

	if got.status != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusConflict, got.body)
	}
	if code := decodeProblem(t, got).Code; code != roomNameTakenCode {
		t.Errorf("problem code = %q, want %q", code, roomNameTakenCode)
	}
}

func TestRoomNotFoundForMissingOrInvalidIds(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	createRoom(t, baseURL, admin, roomBody(t, "Board room", 8, nil))
	cases := []struct {
		name string
		id   string
	}{
		{"id that does not exist", "999"},
		{"id that is not a number", "abc"},
		{"id of zero", "0"},
		{"negative id", "-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := getRoom(t, baseURL, admin, tc.id)
			if got.status != http.StatusNotFound {
				t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusNotFound, got.body)
			}
			if code := decodeProblem(t, got).Code; code != roomNotFoundCode {
				t.Errorf("problem code = %q, want %q", code, roomNotFoundCode)
			}
		})
	}
}

func roomBodyWithoutDays(t testing.TB, name string, capacity any, dayOverrides map[string]any, missingDays ...string) []byte {
	t.Helper()
	fields := roomFields(name, capacity, dayOverrides)
	hours := fields["opening_hours"].(map[string]any)
	for _, day := range missingDays {
		delete(hours, day)
	}
	return marshal(t, fields)
}

func bodyWithField(t testing.TB, key string, value any) []byte {
	t.Helper()
	fields := roomFields("unknown field", 10, nil)
	fields[key] = value
	return marshal(t, fields)
}

func bodyWithHoursDay(t testing.TB, day string, value any) []byte {
	t.Helper()
	fields := roomFields("unknown day", 10, map[string]any{day: value})
	return marshal(t, fields)
}
