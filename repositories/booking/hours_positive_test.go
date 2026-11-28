package booking

import (
	"encoding/json"
	"testing"
	"time"

	"roombooking/services/booking"
)

func TestEncodedHoursUnmarshalAsDayNumberKeys(t *testing.T) {
	hours := booking.OpeningHours{
		time.Monday:   {Open: 8, Close: 18},
		time.Saturday: {Open: 0, Close: 24},
	}
	text, err := encodeHours(hours)
	if err != nil {
		t.Fatalf("encodeHours: %v", err)
	}
	var decoded map[string]struct{ Open, Close int }
	if err := json.Unmarshal([]byte(text), &decoded); err != nil {
		t.Fatalf("encoded text %q is not JSON hours: %v", text, err)
	}
	want := map[string]struct{ Open, Close int }{
		"1": {Open: 8, Close: 18},
		"6": {Open: 0, Close: 24},
	}
	if len(decoded) != len(want) {
		t.Fatalf("encoded text %q has %d keys, want %d", text, len(decoded), len(want))
	}
	for key, wantDay := range want {
		if decoded[key] != wantDay {
			t.Fatalf("encoded day %q = %+v, want %+v", key, decoded[key], wantDay)
		}
	}
}

func TestOpeningHoursRoundTripThroughText(t *testing.T) {
	rows := []struct {
		label string
		hours booking.OpeningHours
	}{
		{label: "no days open", hours: booking.OpeningHours{}},
		{label: "one day", hours: booking.OpeningHours{time.Wednesday: {Open: 9, Close: 17}}},
		{label: "all seven days", hours: booking.OpeningHours{
			time.Sunday:    {Open: 0, Close: 24},
			time.Monday:    {Open: 8, Close: 18},
			time.Tuesday:   {Open: 8, Close: 18},
			time.Wednesday: {Open: 8, Close: 18},
			time.Thursday:  {Open: 8, Close: 18},
			time.Friday:    {Open: 8, Close: 18},
			time.Saturday:  {Open: 10, Close: 14},
		}},
		{label: "Sunday all day", hours: booking.OpeningHours{time.Sunday: {Open: 0, Close: 24}}},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			text, err := encodeHours(row.hours)
			if err != nil {
				t.Fatalf("encodeHours: %v", err)
			}
			decoded, err := decodeHours(text)
			if err != nil {
				t.Fatalf("decodeHours(%q): %v", text, err)
			}
			for day := time.Sunday; day <= time.Saturday; day++ {
				want, wantOpen := row.hours[day]
				have, haveOpen := decoded[day]
				if haveOpen != wantOpen || have != want {
					t.Fatalf("hours on %v = %+v (present %t), want %+v (present %t)", day, have, haveOpen, want, wantOpen)
				}
			}
		})
	}
}
