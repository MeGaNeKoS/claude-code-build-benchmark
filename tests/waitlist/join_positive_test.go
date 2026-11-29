package waitlist

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"roombooking/tests/testapp"
)

func TestMemberJoinsTheWaitlistForAFullSlot(t *testing.T) {
	t.Parallel()
	_, baseURL, admin := startedProgram(t, testapp.Options{})
	roomID := createRoom(t, baseURL, admin, "One seat", 1, hoursEveryDay(openHour, closeHour))
	first := testapp.MemberToken(t, baseURL, "first@example.com")
	if got := bookSeat(t, baseURL, first, roomID, slotStart); got.status != http.StatusCreated {
		t.Fatalf("setup booking: status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	waiting := testapp.MemberToken(t, baseURL, "waiting@example.com")

	got := joinWaitlistFor(t, baseURL, waiting, roomID, slotStart)

	if got.status != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body %s", got.status, http.StatusCreated, got.body)
	}
	var fields map[string]any
	if err := json.Unmarshal(got.body, &fields); err != nil {
		t.Fatalf("decode waitlist entry from %s: %v", got.body, err)
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if want := []string{"end", "joined_at", "room_id", "start"}; !slices.Equal(keys, want) {
		t.Errorf("entry fields = %v, want %v", keys, want)
	}
	joined := decodeJoined(t, got)
	if joined.RoomID != roomID {
		t.Errorf("room_id = %d, want %d", joined.RoomID, roomID)
	}
	if joined.Start != slotStart {
		t.Errorf("start = %q, want %q", joined.Start, slotStart)
	}
	if joined.End != slotEnd {
		t.Errorf("end = %q, want %q", joined.End, slotEnd)
	}
	if joined.JoinedAt != joinedAtInstant {
		t.Errorf("joined_at = %q, want %q", joined.JoinedAt, joinedAtInstant)
	}
}
