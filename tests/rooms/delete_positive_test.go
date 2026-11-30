package rooms_test

import (
	"net/http"
	"testing"
	"time"

	"roombooking/tests/harness"
)

func TestDeleteRespondsNoContentAndDropsTheRoomFromTheList(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	createRoomWith(t, instance, admin, shopName, 2, hallHours())
	response := instance.DeleteRoom(t, admin, hall.ID).RequireStatus(t, http.StatusNoContent)
	if len(response.Body) != 0 {
		t.Errorf("body %q, want an empty body", response.Body)
	}
	requireListedNames(t, instance, harness.Bearer(memberToken(t, instance)), shopName)
}

func TestBookingsThatHaveStartedOrEndedDoNotBlockDelete(t *testing.T) {
	cases := []struct {
		name         string
		clockAdvance time.Duration
	}{
		{name: "slot in progress", clockAdvance: inProgressSlotClockAdvance},
		{name: "slot ended", clockAdvance: passedSlotClockAdvance},
	}
	for _, bookingCase := range cases {
		t.Run(bookingCase.name, func(t *testing.T) {
			instance := harness.Start(t, harness.Options{})
			admin := instance.AdminToken(t)
			room := createRoomWith(t, instance, admin, hallName, 2, harness.AlwaysOpenHours())
			member := signedInMember(t, instance, "member@example.test")
			bookSlot(t, instance, member, room.ID, wednesdaySlotStart)
			instance.Clock.Advance(bookingCase.clockAdvance)
			instance.DeleteRoom(t, instance.AdminToken(t), room.ID).RequireStatus(t, http.StatusNoContent)
		})
	}
}

func TestDeletedRoomsNameIsTakenByANewRoomWithANewID(t *testing.T) {
	instance := harness.Start(t, harness.Options{})
	admin := instance.AdminToken(t)
	hall := createRoomWith(t, instance, admin, hallName, 2, hallHours())
	instance.DeleteRoom(t, admin, hall.ID).RequireStatus(t, http.StatusNoContent)
	var again roomView
	instance.CreateRoom(t, admin, harness.RoomBody(t, "HALL", 2, hallHours())).RequireStatus(t, http.StatusCreated).Decode(t, &again)
	if again.ID == hall.ID {
		t.Errorf("new room id %d equals the deleted room id", again.ID)
	}
}
