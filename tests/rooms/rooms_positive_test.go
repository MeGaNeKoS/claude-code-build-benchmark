package rooms

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"roombooking/tests/testapp"
)

func TestAdminCreatesARoomWithClosedDays(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)

	got := createRoom(t, baseURL, admin, roomBody(t, "  Board room  ", 12, map[string]any{
		"saturday": nil,
		"sunday":   nil,
	}))

	if got.status != http.StatusCreated {
		t.Fatalf("create room: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	room := decodeRoom(t, got)
	if room.ID <= 0 {
		t.Errorf("room id = %d, want a positive id", room.ID)
	}
	if room.Name != "Board room" {
		t.Errorf("room name = %q, want the trimmed %q", room.Name, "Board room")
	}
	if room.Capacity != 12 {
		t.Errorf("room capacity = %d, want 12", room.Capacity)
	}
	for _, day := range weekdays {
		if _, present := room.OpeningHours[day]; !present {
			t.Errorf("opening_hours is missing %s", day)
		}
	}
	if room.OpeningHours["saturday"] != nil || room.OpeningHours["sunday"] != nil {
		t.Errorf("closed days echoed as %+v and %+v, want null", room.OpeningHours["saturday"], room.OpeningHours["sunday"])
	}
	if monday := room.OpeningHours["monday"]; monday == nil || monday.Open != openHour || monday.Close != closeHour {
		t.Errorf("monday echoed as %+v, want open %d close %d", monday, openHour, closeHour)
	}
}

func TestMemberListsRoomsByNameAndFetchesOneById(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	member := testapp.MemberToken(t, baseURL, "member@example.com")
	createRoom(t, baseURL, admin, roomBody(t, "b room", 4, nil))
	createRoom(t, baseURL, admin, roomBody(t, "A room", 6, nil))

	list := listRooms(t, baseURL, member)
	if list.status != http.StatusOK {
		t.Fatalf("list rooms: status = %d, want %d; body %s", list.status, http.StatusOK, list.body)
	}
	rooms := decodeRooms(t, list)
	if len(rooms) != 2 || rooms[0].Name != "A room" || rooms[1].Name != "b room" {
		t.Fatalf("list rooms names = %v, want [A room b room]", roomNames(rooms))
	}

	byID := getRoom(t, baseURL, member, strconv.FormatInt(rooms[0].ID, 10))
	if byID.status != http.StatusOK {
		t.Fatalf("get room: status = %d, want %d; body %s", byID.status, http.StatusOK, byID.body)
	}
	if got := decodeRoom(t, byID); got.Name != "A room" || got.Capacity != 6 {
		t.Errorf("get room = %+v, want name %q capacity 6", got, "A room")
	}
}

func TestAcceptedRoomRulesAreStored(t *testing.T) {
	t.Parallel()
	program := testapp.New(t, testapp.Options{})
	baseURL := program.Server.URL
	admin := testapp.AdminToken(t, baseURL)
	cases := []struct {
		name         string
		roomName     string
		capacity     int
		dayOverrides map[string]any
	}{
		{"capacity of one", "capacity one", 1, nil},
		{"capacity of five hundred", "capacity five hundred", 500, nil},
		{"name of one hundred characters", strings.Repeat("é", 100), 10, nil},
		{"opens at midnight and closes at the end of the day", "midnight room", 10, map[string]any{
			"monday": map[string]int{"open": 0, "close": 24},
		}},
		{"opens at eleven pm and closes at the end of the day", "late room", 10, map[string]any{
			"monday": map[string]int{"open": 23, "close": 24},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := createRoom(t, baseURL, admin, roomBody(t, tc.roomName, tc.capacity, tc.dayOverrides))
			if got.status != http.StatusCreated {
				t.Fatalf("create room: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
			}
		})
	}
}

func roomNames(rooms []roomReply) []string {
	names := make([]string, 0, len(rooms))
	for _, room := range rooms {
		names = append(names, room.Name)
	}
	return names
}
