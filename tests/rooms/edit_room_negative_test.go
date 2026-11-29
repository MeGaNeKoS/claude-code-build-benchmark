package rooms

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/testapp"
)

const (
	authorizationRequiredCode = "authorization_required"
	roomEditStrandsCode       = "room_edit_strands_bookings"
	tenAMSlot                 = "2026-01-02T10:00:00Z"
	threePMSlot               = "2026-01-02T15:00:00Z"
	strandingRoomCapacity     = 3
	strandingFirstOpenHour    = 9
	strandingLastCloseHour    = 17
	strandingNarrowClose      = 14
)

type slotTakers struct {
	start  string
	takers int
}

type strandingCase struct {
	name         string
	bookings     []slotTakers
	capacity     int
	hours        map[string]any
	wantAffected int
}

func TestEditRoomRefusesCallersAndUnknownRooms(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	live := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Live room", 8, nil))).ID
	deleted := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Gone room", 8, nil))).ID
	softDeleteRoom(t, program, deleted)
	body := roomBody(t, "Edited", 5, nil)
	cases := []struct {
		name       string
		token      string
		id         string
		wantStatus int
		wantCode   string
	}{
		{"member", member, roomIDText(live), http.StatusForbidden, adminOnlyCode},
		{"no token", "", roomIDText(live), unauthorizedStatus, authorizationRequiredCode},
		{"id that does not exist", admin, "999", http.StatusNotFound, roomNotFoundCode},
		{"id that is not a number", admin, "abc", http.StatusNotFound, roomNotFoundCode},
		{"deleted room", admin, roomIDText(deleted), http.StatusNotFound, roomNotFoundCode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := putRoom(t, baseURL, tc.token, tc.id, body)
			if got.status != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			if code := decodeProblem(t, got).Code; code != tc.wantCode {
				t.Errorf("problem code = %q, want %q", code, tc.wantCode)
			}
		})
	}
}

func TestEditRoomRefusesBadFields(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	id := roomIDText(decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", 8, nil))).ID)
	cases := []struct {
		name       string
		body       []byte
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{"name empty after trimming", roomBody(t, "   ", 10, nil), http.StatusUnprocessableEntity, validationCode, []string{nameField}},
		{"capacity of zero", roomBody(t, "zero", 0, nil), http.StatusUnprocessableEntity, validationCode, []string{capacityField}},
		{"day closing after the last hour", roomBody(t, "late", 10, map[string]any{
			"monday": map[string]int{"open": 9, "close": 25},
		}), http.StatusUnprocessableEntity, validationCode, []string{"opening_hours.monday"}},
		{"unknown top level field", bodyWithField(t, "colour", "red"), http.StatusBadRequest, requestInvalidCode, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := putRoom(t, baseURL, admin, id, tc.body)
			if got.status != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", got.status, tc.wantStatus, got.body)
			}
			problem := decodeProblem(t, got)
			if problem.Code != tc.wantCode {
				t.Errorf("problem code = %q, want %q", problem.Code, tc.wantCode)
			}
			if tc.wantFields != nil {
				if fields := fieldNames(problem); !reflect.DeepEqual(fields, tc.wantFields) {
					t.Errorf("error fields = %v, want %v", fields, tc.wantFields)
				}
			}
		})
	}
}

func TestEditRoomRefusesAnotherLiveRoomsName(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	createRoom(t, baseURL, admin, roomBody(t, "Alpha", 4, nil))
	beta := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Beta", 4, nil))).ID

	got := putRoom(t, baseURL, admin, roomIDText(beta), roomBody(t, " alpha ", 4, nil))

	if got.status != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusConflict, got.body)
	}
	if code := decodeProblem(t, got).Code; code != roomNameTakenCode {
		t.Errorf("problem code = %q, want %q", code, roomNameTakenCode)
	}
}

func TestEditRoomRefusesStrandingBookingsAndLeavesTheRoomUnchanged(t *testing.T) {
	t.Parallel()
	cases := []strandingCase{
		{
			name:         "hours narrowed past two bookings",
			bookings:     []slotTakers{{threePMSlot, 2}},
			capacity:     strandingRoomCapacity,
			hours:        hoursEveryDay(strandingFirstOpenHour, strandingNarrowClose),
			wantAffected: 2,
		},
		{
			name:         "capacity cut under a slot with three bookings",
			bookings:     []slotTakers{{tenAMSlot, 3}},
			capacity:     1,
			hours:        hoursEveryDay(strandingFirstOpenHour, strandingLastCloseHour),
			wantAffected: 2,
		},
		{
			name:         "hours narrowed and capacity cut at once",
			bookings:     []slotTakers{{tenAMSlot, 3}, {threePMSlot, 2}},
			capacity:     1,
			hours:        hoursEveryDay(strandingFirstOpenHour, strandingNarrowClose),
			wantAffected: 4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertEditStrands(t, tc)
		})
	}
}

func assertEditStrands(t *testing.T, tc strandingCase) {
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	roomID := decodeRoom(t, createRoom(t, baseURL, admin, roomBody(t, "Board room", strandingRoomCapacity, nil))).ID
	takers := make([]string, 0, strandingRoomCapacity)
	for index := range strandingRoomCapacity {
		takers = append(takers, testapp.MemberToken(t, baseURL, fmt.Sprintf("taker%d@example.com", index)))
	}
	for _, group := range tc.bookings {
		for taker := range group.takers {
			if got := bookSlot(t, baseURL, takers[taker], roomID, group.start); got.status != http.StatusCreated {
				t.Fatalf("book %s: status = %d, want %d; body %s", group.start, got.status, http.StatusCreated, got.body)
			}
		}
	}
	before := decodeRoom(t, getRoom(t, baseURL, admin, roomIDText(roomID)))

	got := putRoom(t, baseURL, admin, roomIDText(roomID), roomBody(t, "Board room", tc.capacity, tc.hours))

	if got.status != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusConflict, got.body)
	}
	problem := decodeProblem(t, got)
	if problem.Code != roomEditStrandsCode {
		t.Errorf("problem code = %q, want %q", problem.Code, roomEditStrandsCode)
	}
	if problem.AffectedBookings == nil || *problem.AffectedBookings != tc.wantAffected {
		t.Errorf("affected_bookings = %v, want %d", problem.AffectedBookings, tc.wantAffected)
	}
	after := decodeRoom(t, getRoom(t, baseURL, admin, roomIDText(roomID)))
	if !reflect.DeepEqual(after, before) {
		t.Errorf("room after refused edit = %+v, want unchanged %+v", after, before)
	}
}
