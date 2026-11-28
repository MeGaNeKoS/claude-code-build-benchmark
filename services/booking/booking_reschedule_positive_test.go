package booking

import (
	"context"
	"testing"
)

func TestRescheduleBookingMovesTheBookingAndKeepsItsIdentity(t *testing.T) {
	rows := []struct {
		name     string
		roomID   RoomID
		start    string
		wantRoom RoomID
	}{
		{"another hour in the same room", "room-1", "2026-06-01T11:00:00Z", "room-1"},
		{"the same hour in another room", "room-2", "2026-06-01T10:00:00Z", "room-2"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			original := changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")
			store := &fakeStore{
				rooms:    []Room{{ID: "room-1", Capacity: 2, Hours: validHours}, {ID: "room-2", Capacity: 2, Hours: validHours}},
				bookings: []Booking{original},
			}
			service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))

			got, err := service.RescheduleBooking(context.Background(), testCaller, "booking-7", row.roomID, mustParseInstant(t, row.start))
			if err != nil {
				t.Fatalf("RescheduleBooking: %v", err)
			}
			if got.ID != original.ID || got.Account != original.Account || got.State != StateConfirmed || !got.CreatedAt.Equal(original.CreatedAt) {
				t.Fatalf("RescheduleBooking changed identity: %+v", got)
			}
			if got.RoomID != row.wantRoom || !got.Start.Equal(mustParseInstant(t, row.start)) {
				t.Fatalf("RescheduleBooking returned room %q at %v, want %q at %s", got.RoomID, got.Start, row.wantRoom, row.start)
			}
			if !sameBooking(store.bookings[0], got) {
				t.Fatalf("stored booking %+v does not match returned %+v", store.bookings[0], got)
			}
		})
	}
}
