package rest

import (
	"net/http"
	"strings"
	"testing"

	"roombooking/services/accounts"
)

func TestRoomRoutesRefuseMembersAndAnonymousCallers(t *testing.T) {
	rows := []struct {
		label      string
		token      func(t *testing.T, rig roomsRig) accounts.Token
		wantStatus int
		wantCode   string
	}{
		{
			label:      "member",
			token:      func(t *testing.T, rig roomsRig) accounts.Token { return rig.memberToken(t) },
			wantStatus: http.StatusForbidden,
			wantCode:   "permission_required",
		},
		{
			label:      "anonymous",
			token:      func(*testing.T, roomsRig) accounts.Token { return "" },
			wantStatus: http.StatusUnauthorized,
			wantCode:   "authorization_required",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			token := row.token(t, rig)
			recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, token, roomBody("Meeting", 8, roomHoursNone))
			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			if problem := decodeProblem(t, recorder.Body); problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
			if rooms := listedRooms(t, rig.handler, rig.adminToken(t)); len(rooms) != 0 {
				t.Fatalf("refused request created rooms: %v", rooms)
			}
		})
	}
}

func TestCreateRoomRefusesRulesWith422AndFields(t *testing.T) {
	rows := []struct {
		label      string
		body       string
		wantFields []string
	}{
		{
			label:      "name of 101 characters",
			body:       roomBody(strings.Repeat("a", 101), 8, roomHoursNone),
			wantFields: []string{"name:name_length"},
		},
		{
			label:      "capacity zero",
			body:       roomBody("Meeting", 0, roomHoursNone),
			wantFields: []string{"capacity:capacity_range"},
		},
		{
			label:      "Monday open 18 close 8",
			body:       roomBody("Meeting", 8, `{"monday":{"open":18,"close":8}}`),
			wantFields: []string{"opening_hours.monday:invalid_hours"},
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, rig.adminToken(t), row.body)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422, body %s", recorder.Code, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != "validation_failed" {
				t.Fatalf("code = %q, want validation_failed", problem.Code)
			}
			if got := fieldCodesOf(problem.Errors); strings.Join(got, ",") != strings.Join(row.wantFields, ",") {
				t.Fatalf("field errors = %v, want %v", got, row.wantFields)
			}
		})
	}
}

func TestCreateRoomRefusesDuplicateNameWith409(t *testing.T) {
	rig := newRoomsRig(t)
	admin := rig.adminToken(t)
	mustCreateRoom(t, rig.handler, admin, "Meeting")

	recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, admin, roomBody("MEETING", 8, roomHoursNone))

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "room_name_taken" {
		t.Fatalf("code = %q, want room_name_taken", problem.Code)
	}
}

func TestReadRoomAnswers404ForUnknownID(t *testing.T) {
	rig := newRoomsRig(t)
	member := rig.memberToken(t)

	recorder := authorizedRequest(rig.handler, http.MethodGet, roomsPath+"/room-missing", member, "")

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404, body %s", recorder.Code, recorder.Body.String())
	}
	if problem := decodeProblem(t, recorder.Body); problem.Code != "room_not_found" {
		t.Fatalf("code = %q, want room_not_found", problem.Code)
	}
}

func TestCreateRoomRefusesNonWholeHoursAndWrongTypesBeforeCreating(t *testing.T) {
	rows := []struct {
		label      string
		body       string
		wantStatus int
		wantCode   string
		wantFields []string
	}{
		{
			label:      "fractional open hour",
			body:       roomBody("Meeting", 8, `{"monday":{"open":8.5,"close":18}}`),
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "validation_failed",
			wantFields: []string{"opening_hours.monday.open:invalid_hour"},
		},
		{
			label:      "unknown weekday key",
			body:       roomBody("Meeting", 8, `{"funday":null}`),
			wantStatus: http.StatusBadRequest,
			wantCode:   "request_invalid",
		},
		{
			label:      "quoted hour",
			body:       roomBody("Meeting", 8, `{"monday":{"open":"8","close":18}}`),
			wantStatus: http.StatusBadRequest,
			wantCode:   "request_invalid",
		},
		{
			label:      "fractional capacity",
			body:       `{"name":"Meeting","capacity":2.5,"opening_hours":{}}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "request_invalid",
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			rig := newRoomsRig(t)
			recorder := authorizedRequest(rig.handler, http.MethodPost, roomsPath, rig.adminToken(t), row.body)
			if recorder.Code != row.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", recorder.Code, row.wantStatus, recorder.Body.String())
			}
			problem := decodeProblem(t, recorder.Body)
			if problem.Code != row.wantCode {
				t.Fatalf("code = %q, want %q", problem.Code, row.wantCode)
			}
			if got := fieldCodesOf(problem.Errors); strings.Join(got, ",") != strings.Join(row.wantFields, ",") {
				t.Fatalf("field errors = %v, want %v", got, row.wantFields)
			}
			if rooms := listedRooms(t, rig.handler, rig.adminToken(t)); len(rooms) != 0 {
				t.Fatalf("refused request created rooms: %v", rooms)
			}
		})
	}
}
