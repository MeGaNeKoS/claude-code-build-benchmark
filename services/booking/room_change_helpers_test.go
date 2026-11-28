package booking

import (
	"time"
)

func mondayOpenBetween(open, close Hour) OpeningHours {
	return OpeningHours{time.Monday: {Open: open, Close: close}}
}

func labRoom(capacity int, hours OpeningHours) Room {
	return Room{ID: "room-1", Name: "Lab", Capacity: capacity, Hours: hours, CreatedAt: testStart}
}

func bookingAt(id string, room RoomID, start time.Time) Booking {
	return Booking{ID: BookingID(id), Account: "account-1", RoomID: room, Start: start, State: StateConfirmed, CreatedAt: testStart}
}

func sameInstants(got, want []time.Time) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if !got[index].Equal(want[index]) {
			return false
		}
	}
	return true
}
