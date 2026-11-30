package rooms_test

import (
	"net/http"
	"reflect"
	"testing"

	"roombooking/tests/harness"
)

func TestRoomListOrdersByNameAndDropsDeletedRooms(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	for _, name := range []string{"beta", "Alpha"} {
		instance.CreateRoom(t, admin, harness.RoomBody(t, name, 5, hallHours())).RequireStatus(t, http.StatusCreated)
	}
	var gamma roomView
	instance.CreateRoom(t, admin, harness.RoomBody(t, "gamma", 5, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &gamma)
	member := harness.Bearer(memberToken(t, instance))
	requireListedNames(t, instance, member, "Alpha", "beta", "gamma")
	instance.DeleteRoom(t, admin, gamma.ID).RequireStatus(t, http.StatusNoContent)
	requireListedNames(t, instance, member, "Alpha", "beta")
}

func requireListedNames(t *testing.T, instance *harness.Instance, authorization string, want ...string) {
	t.Helper()
	var list roomListView
	instance.Do(t, harness.Request{Method: http.MethodGet, Path: "/rooms", Authorization: authorization}).RequireStatus(t, http.StatusOK).Decode(t, &list)
	got := make([]string, 0, len(list.Rooms))
	for _, room := range list.Rooms {
		got = append(got, room.Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
}
