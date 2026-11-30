package harness

import (
	"fmt"
	"net/http"
	"testing"
)

const (
	roomsPath           = "/rooms"
	alwaysOpenCapacity  = 5
	alwaysOpenFirstHour = 0
	alwaysOpenLastHour  = 24
)

var weekdayNames = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

func AlwaysOpenHours() map[string]any {
	hours := make(map[string]any, len(weekdayNames))
	for _, day := range weekdayNames {
		hours[day] = map[string]int{"open": alwaysOpenFirstHour, "close": alwaysOpenLastHour}
	}
	return hours
}

func RoomBody(t *testing.T, name string, capacity int, openingHours map[string]any) string {
	t.Helper()
	return JSONBody(t, map[string]any{"name": name, "capacity": capacity, "opening_hours": openingHours})
}

func (i *Instance) CreateRoom(t *testing.T, token, body string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodPost, Path: roomsPath, Authorization: Bearer(token), Body: body})
}

func (i *Instance) CreateAlwaysOpenRoom(t *testing.T, name string) int64 {
	t.Helper()
	body := RoomBody(t, name, alwaysOpenCapacity, AlwaysOpenHours())
	var room struct {
		ID int64 `json:"id"`
	}
	i.CreateRoom(t, i.AdminToken(t), body).RequireStatus(t, http.StatusCreated).Decode(t, &room)
	return room.ID
}

func (i *Instance) EditRoom(t *testing.T, token string, roomID int64, body string) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodPut, Path: fmt.Sprintf("%s/%d", roomsPath, roomID), Authorization: Bearer(token), Body: body})
}

func (i *Instance) DeleteRoom(t *testing.T, token string, roomID int64) Response {
	t.Helper()
	return i.Do(t, Request{Method: http.MethodDelete, Path: fmt.Sprintf("%s/%d", roomsPath, roomID), Authorization: Bearer(token)})
}
