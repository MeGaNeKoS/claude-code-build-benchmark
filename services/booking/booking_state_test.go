package booking

import (
	"errors"
	"testing"
)

func TestNextBookingStatusFollowsEveryEvent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		current BookingStatus
		event   bookingEvent
		want    BookingStatus
		wantErr error
	}{
		{name: "confirmed then cancel", current: StatusConfirmed, event: eventCancel, want: StatusCancelled},
		{name: "confirmed then reschedule", current: StatusConfirmed, event: eventReschedule, want: StatusConfirmed},
		{name: "cancelled then cancel", current: StatusCancelled, event: eventCancel, wantErr: ErrBookingCancelled},
		{name: "cancelled then reschedule", current: StatusCancelled, event: eventReschedule, wantErr: ErrBookingCancelled},
		{name: "unknown status then cancel", current: BookingStatus("archived"), event: eventCancel, wantErr: errUnknownBookingStatus},
		{name: "unknown status then reschedule", current: BookingStatus("archived"), event: eventReschedule, wantErr: errUnknownBookingStatus},
		{name: "confirmed then unknown event", current: StatusConfirmed, event: bookingEvent(99), wantErr: errUnknownBookingEvent},
		{name: "cancelled then unknown event", current: StatusCancelled, event: bookingEvent(99), wantErr: errUnknownBookingEvent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := nextBookingStatus(tc.current, tc.event)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("next status = %q, want %q", got, tc.want)
			}
		})
	}
}
