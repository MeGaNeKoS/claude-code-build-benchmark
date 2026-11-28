package booking

import (
	"testing"
	"time"

	"roombooking/services/booking"
)

func TestOpeningHoursRoundTripThroughText(t *testing.T) {
	hours := booking.OpeningHours{
		time.Monday:   {Open: 8, Close: 18},
		time.Saturday: {Open: 0, Close: 24},
	}
	text, err := encodeHours(hours)
	if err != nil {
		t.Fatalf("encodeHours: %v", err)
	}
	decoded, err := decodeHours(text)
	if err != nil {
		t.Fatalf("decodeHours(%q): %v", text, err)
	}
	for day := time.Sunday; day <= time.Saturday; day++ {
		want, wantOpen := hours[day]
		have, haveOpen := decoded[day]
		if haveOpen != wantOpen || have != want {
			t.Fatalf("hours on %v = %+v (present %t), want %+v (present %t)", day, have, haveOpen, want, wantOpen)
		}
	}
}

func TestEmptyOpeningHoursRoundTripThroughText(t *testing.T) {
	text, err := encodeHours(booking.OpeningHours{})
	if err != nil {
		t.Fatalf("encodeHours: %v", err)
	}
	decoded, err := decodeHours(text)
	if err != nil {
		t.Fatalf("decodeHours(%q): %v", text, err)
	}
	if len(decoded) != 0 {
		t.Fatalf("decoded %d days from empty hours, want 0", len(decoded))
	}
}
