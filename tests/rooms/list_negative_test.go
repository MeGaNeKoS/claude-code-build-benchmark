package rooms_test

import (
	"fmt"
	"net/http"
	"testing"

	"roombooking/tests/harness"
)

func TestDeletedRoomIsNotReadable(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	var gamma roomView
	instance.CreateRoom(t, admin, harness.RoomBody(t, "gamma", 5, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &gamma)
	instance.DeleteRoom(t, admin, gamma.ID).RequireStatus(t, http.StatusNoContent)
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: fmt.Sprintf("/rooms/%d", gamma.ID), Authorization: harness.Bearer(memberToken(t, instance))}).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
}

func TestUnknownRoomIsNotFound(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	token := harness.Bearer(memberToken(t, instance))
	rows := []string{"/rooms/999", "/rooms/0", "/rooms/abc"}
	for _, path := range rows {
		t.Run(path, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodGet, Path: path, Authorization: token}).RequireProblem(t, http.StatusNotFound, roomNotFoundCode)
		})
	}
}

func TestRoomReadsRequireAToken(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	rows := []string{"/rooms", "/rooms/1"}
	for _, path := range rows {
		t.Run(path, func(t *testing.T) {
			instance.Do(t, harness.Request{Method: http.MethodGet, Path: path}).RequireProblem(t, http.StatusUnauthorized, unauthenticatedCode)
		})
	}
}
