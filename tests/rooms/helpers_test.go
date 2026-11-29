package rooms

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const (
	roomsPath          = "/v1/rooms"
	openHour           = 9
	closeHour          = 17
	nameField          = "name"
	capacityField      = "capacity"
	validationCode     = "validation_failed"
	requestInvalidCode = "request_invalid"
)

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

type reply struct {
	status int
	body   []byte
}

type hoursReply struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomReply struct {
	ID           int64                  `json:"id"`
	Name         string                 `json:"name"`
	Capacity     int                    `json:"capacity"`
	OpeningHours map[string]*hoursReply `json:"opening_hours"`
}

type roomListReply struct {
	Rooms []roomReply `json:"rooms"`
}

type problemReply struct {
	Code   string       `json:"code"`
	Errors []fieldError `json:"errors"`
}

type fieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

func send(t testing.TB, method, url, token string, body []byte) reply {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build %s %s: %v", method, url, err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send %s %s: %v", method, url, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response from %s %s: %v", method, url, err)
		}
	}()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response from %s %s: %v", method, url, err)
	}
	return reply{status: response.StatusCode, body: got}
}

func createRoom(t testing.TB, baseURL, token string, body []byte) reply {
	t.Helper()
	return send(t, http.MethodPost, baseURL+roomsPath, token, body)
}

func listRooms(t testing.TB, baseURL, token string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+roomsPath, token, nil)
}

func getRoom(t testing.TB, baseURL, token, id string) reply {
	t.Helper()
	return send(t, http.MethodGet, baseURL+roomsPath+"/"+id, token, nil)
}

func roomFields(name string, capacity any, dayOverrides map[string]any) map[string]any {
	hours := make(map[string]any, len(weekdays))
	for _, day := range weekdays {
		hours[day] = map[string]int{"open": openHour, "close": closeHour}
	}
	for day, value := range dayOverrides {
		hours[day] = value
	}
	return map[string]any{"name": name, "capacity": capacity, "opening_hours": hours}
}

func roomBody(t testing.TB, name string, capacity any, dayOverrides map[string]any) []byte {
	t.Helper()
	return marshal(t, roomFields(name, capacity, dayOverrides))
}

func marshal(t testing.TB, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode body: %v", err)
	}
	return encoded
}

func decodeRoom(t testing.TB, got reply) roomReply {
	t.Helper()
	var room roomReply
	if err := json.Unmarshal(got.body, &room); err != nil {
		t.Fatalf("decode room from %s: %v", got.body, err)
	}
	return room
}

func decodeRooms(t testing.TB, got reply) []roomReply {
	t.Helper()
	var list roomListReply
	if err := json.Unmarshal(got.body, &list); err != nil {
		t.Fatalf("decode room list from %s: %v", got.body, err)
	}
	return list.Rooms
}

func decodeProblem(t testing.TB, got reply) problemReply {
	t.Helper()
	var problem problemReply
	if err := json.Unmarshal(got.body, &problem); err != nil {
		t.Fatalf("decode problem from %s: %v", got.body, err)
	}
	return problem
}

func fieldNames(problem problemReply) []string {
	names := make([]string, 0, len(problem.Errors))
	for _, entry := range problem.Errors {
		names = append(names, entry.Field)
	}
	return names
}
