package rest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"roombooking/services/booking"
)

func strandingSlots(count int) []time.Time {
	slots := make([]time.Time, 0, count)
	start := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	for i := range count {
		slots = append(slots, start.Add(time.Duration(i)*time.Hour))
	}
	return slots
}

func TestStrandedSlotsAppErrorListsSlotsInConfiguredZone(t *testing.T) {
	err := &booking.EditStrandsBookingsError{Slots: strandingSlots(2), Total: 2}

	converted := strandedSlotsAppError(err, roomZone)

	var appErr *AppError
	if !errors.As(converted, &appErr) {
		t.Fatalf("converted error = %T, want *AppError", converted)
	}
	wantSlots := []string{"2026-11-30T10:00:00+02:00", "2026-11-30T11:00:00+02:00"}
	if appErr.ProblemCode != EditStrandsBookings || !reflect.DeepEqual(appErr.StrandedSlots, wantSlots) || appErr.StrandedTotal != 2 {
		t.Fatalf("app error = %+v, want edit_strands_bookings with two slots", appErr)
	}
}

func TestStrandedSlotsAppErrorListsAtMostTwentySlots(t *testing.T) {
	err := &booking.EditStrandsBookingsError{Slots: strandingSlots(25), Total: 25}

	var appErr *AppError
	if !errors.As(strandedSlotsAppError(err, roomZone), &appErr) {
		t.Fatal("converted error is not an *AppError")
	}
	if len(appErr.StrandedSlots) != booking.MaxListedStrandedSlots || appErr.StrandedTotal != 25 {
		t.Fatalf("listed %d slots with total %d, want %d listed and total 25", len(appErr.StrandedSlots), appErr.StrandedTotal, booking.MaxListedStrandedSlots)
	}
}
