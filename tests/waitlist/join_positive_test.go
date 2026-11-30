package waitlist_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"testing"

	"roombooking/tests/harness"
)

var joinedEntryKeys = []string{"created_at", "id", "room_id", "room_name", "slot_end", "slot_start", "status"}

func TestJoinFullSlotAnswersAWaitingEntryWithoutAPosition(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, bob, hall.ID, tuesdayTenStart)
	response := instance.JoinWaitlist(t, alice, hall.ID, tuesdayTenStart).RequireStatus(t, http.StatusCreated)
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(response.Body, &fields); err != nil {
		t.Fatalf("decode join body %s: %v", response.Body, err)
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if !reflect.DeepEqual(keys, joinedEntryKeys) {
		t.Errorf("join body keys %v, want %v", keys, joinedEntryKeys)
	}
	var entry entryView
	response.Decode(t, &entry)
	if entry.Status != "waiting" || entry.RoomName != hallName || entry.SlotStart != tuesdayTenStart || entry.SlotEnd != tuesdayTenEnd || entry.CreatedAt != createdAtClock {
		t.Errorf("join body %+v, want waiting Hall at %s to %s created %s", entry, tuesdayTenStart, tuesdayTenEnd, createdAtClock)
	}
	rows := instance.WaitlistRowsAt(t, hall.ID, mustParseInstant(t, tuesdayTenStart))
	if len(rows) != 1 || rows[0].Status != "waiting" || rows[0].EndedAt != nil {
		t.Errorf("waitlist rows %+v, want one waiting row with ended_at NULL", rows)
	}
}

func TestTwoFullRoomsAtOneHourBothAcceptTheJoin(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	hall := createRoom(t, instance, hallName, 1, officeHours())
	shop := createRoom(t, instance, shopName, 1, officeHours())
	bob := signedInMember(t, instance, bobEmail)
	carol := signedInMember(t, instance, carolEmail)
	alice := signedInMember(t, instance, aliceEmail)
	bookSlot(t, instance, bob, hall.ID, tuesdayTenStart)
	bookSlot(t, instance, carol, shop.ID, tuesdayTenStart)
	joinSlot(t, instance, alice, hall.ID, tuesdayTenStart)
	joinSlot(t, instance, alice, shop.ID, tuesdayTenStart)
	names := map[string]bool{}
	for _, entry := range myEntries(t, instance, alice) {
		names[entry.RoomName] = true
	}
	if !names[hallName] || !names[shopName] || len(names) != 2 {
		t.Errorf("alice's entries name %v, want Hall and Shop", names)
	}
}
