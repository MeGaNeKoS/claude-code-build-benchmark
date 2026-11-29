package booking

import (
	"testing"
	"time"
)

const (
	editTestOpenHour  = 9
	editTestCloseHour = 17
	editTestNarrowEnd = 14
)

func TestStrandedBookingsCountsOnlyFutureBookingsThatNoLongerFit(t *testing.T) {
	t.Parallel()
	tenAM := time.Date(2026, time.January, 2, 10, 0, 0, 0, time.UTC).Unix()
	threePM := time.Date(2026, time.January, 2, 15, 0, 0, 0, time.UTC).Unix()
	cases := []struct {
		name   string
		counts map[int64]int
		input  RoomInput
		want   int
	}{
		{
			name:   "every booking fits the hours and the capacity",
			counts: map[int64]int{tenAM: 2},
			input:  RoomInput{Capacity: 3, Hours: openEveryDay(editTestOpenHour, editTestCloseHour)},
			want:   0,
		},
		{
			name:   "a slot exactly at the new capacity strands nothing",
			counts: map[int64]int{tenAM: 1},
			input:  RoomInput{Capacity: 1, Hours: openEveryDay(editTestOpenHour, editTestCloseHour)},
			want:   0,
		},
		{
			name:   "hours narrowed past two bookings",
			counts: map[int64]int{threePM: 2},
			input:  RoomInput{Capacity: 3, Hours: openEveryDay(editTestOpenHour, editTestNarrowEnd)},
			want:   2,
		},
		{
			name:   "capacity cut under a slot with three bookings",
			counts: map[int64]int{tenAM: 3},
			input:  RoomInput{Capacity: 1, Hours: openEveryDay(editTestOpenHour, editTestCloseHour)},
			want:   2,
		},
		{
			name:   "hours and capacity together add up",
			counts: map[int64]int{tenAM: 3, threePM: 2},
			input:  RoomInput{Capacity: 1, Hours: openEveryDay(editTestOpenHour, editTestNarrowEnd)},
			want:   4,
		},
		{
			name:   "a closed day strands every booking on it",
			counts: map[int64]int{tenAM: 2},
			input:  RoomInput{Capacity: 3, Hours: closedFridayHours()},
			want:   2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := strandedBookings(tc.counts, tc.input, time.UTC); got != tc.want {
				t.Errorf("strandedBookings = %d, want %d", got, tc.want)
			}
		})
	}
}

func openEveryDay(open, closing int) WeeklyHours {
	var hours WeeklyHours
	for index := range hours {
		hours[index] = DayHours{Open: open, Close: closing}
	}
	return hours
}

func closedFridayHours() WeeklyHours {
	hours := openEveryDay(editTestOpenHour, editTestCloseHour)
	hours[time.Friday] = DayHours{Closed: true}
	return hours
}
