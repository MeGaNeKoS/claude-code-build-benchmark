package booking

import "testing"

func TestDayHoursBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		day   DayHours
		valid bool
	}{
		{"closed day has no hours", DayHours{Closed: true}, true},
		{"opens at the first hour and closes at the last", DayHours{Open: 0, Close: 24}, true},
		{"opens at the last opening hour", DayHours{Open: 23, Close: 24}, true},
		{"closes at the first closing hour", DayHours{Open: 0, Close: 1}, true},
		{"open below zero", DayHours{Open: -1, Close: 10}, false},
		{"open above twenty three", DayHours{Open: 24, Close: 24}, false},
		{"close below one", DayHours{Open: 0, Close: 0}, false},
		{"close above twenty four", DayHours{Open: 0, Close: 25}, false},
		{"open equal to close", DayHours{Open: 9, Close: 9}, false},
		{"open after close", DayHours{Open: 17, Close: 9}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := checkDayHours(tc.day)
			if (err == nil) != tc.valid {
				t.Fatalf("checkDayHours(%+v) error = %v, want valid = %v", tc.day, err, tc.valid)
			}
		})
	}
}
