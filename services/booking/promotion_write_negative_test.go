package booking

import (
	"context"
	"testing"

	"roombooking/services/accounts"
)

func TestWritesLeaveTheFreedSeatEmptyWhenNobodyWaits(t *testing.T) {
	rows := []struct {
		label         string
		run           func(service *Service) error
		wantConfirmed int
	}{
		{
			label: "cancel",
			run: func(service *Service) error {
				_, err := service.CancelBooking(context.Background(), promotionCaller, "b-holder")
				return err
			},
			wantConfirmed: 0,
		},
		{
			label: "reschedule",
			run: func(service *Service) error {
				_, err := service.RescheduleBooking(context.Background(), promotionCaller, "b-holder", "room-2", juneAt(2, 11))
				return err
			},
			wantConfirmed: 0,
		},
		{
			label: "replace room with a raised capacity",
			run: func(service *Service) error {
				_, err := service.ReplaceRoom(context.Background(), "room-1", roomInput("Blue", 3, openEveryDay))
				return err
			},
			wantConfirmed: 1,
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			store := promotionStore([]Booking{confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10))}, nil)
			service := bookingRig(store, juneAt(0, 12))

			if err := row.run(service); err != nil {
				t.Fatalf("write: %v", err)
			}

			if got := confirmedCountAt(store, "room-1", juneAt(2, 10)); got != row.wantConfirmed {
				t.Fatalf("confirmed bookings at room-1 10:00 = %d, want %d", got, row.wantConfirmed)
			}
		})
	}
}

func TestRefusedOrLoweredWritesPromoteNobody(t *testing.T) {
	rows := []struct {
		label        string
		bookings     []Booking
		blueCapacity int
		run          func(service *Service) error
		refused      bool
	}{
		{
			label:    "cancel by another person",
			bookings: []Booking{confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10))},
			run: func(service *Service) error {
				_, err := service.CancelBooking(context.Background(), accounts.Caller{ID: "account-9"}, "b-holder")
				return err
			},
			refused: true,
		},
		{
			label:    "reschedule to the same room and start",
			bookings: []Booking{confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10))},
			run: func(service *Service) error {
				_, err := service.RescheduleBooking(context.Background(), promotionCaller, "b-holder", "room-1", juneAt(2, 10))
				return err
			},
			refused: true,
		},
		{
			label: "replace that strands the booked slot",
			bookings: []Booking{
				confirmedFixture("b-holder", "account-1", "room-1", juneAt(2, 10)),
				confirmedFixture("b-second", "account-6", "room-1", juneAt(2, 10)),
			},
			run: func(service *Service) error {
				_, err := service.ReplaceRoom(context.Background(), "room-1", roomInput("Blue", 1, openEveryDay))
				return err
			},
			refused: true,
		},
		{
			label:        "replace that lowers capacity over an empty seat",
			blueCapacity: 2,
			run: func(service *Service) error {
				_, err := service.ReplaceRoom(context.Background(), "room-1", roomInput("Blue", 1, openEveryDay))
				return err
			},
			refused: false,
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			store := promotionStore(row.bookings, []WaitingEntry{
				waitingFixture("entry-wait", "account-2", "room-1", juneAt(2, 10), 9),
			})
			if row.blueCapacity > 0 {
				store.rooms[0].Capacity = row.blueCapacity
			}
			service := bookingRig(store, juneAt(0, 12))
			before := confirmedCountAt(store, "room-1", juneAt(2, 10))

			err := row.run(service)

			if (err != nil) != row.refused {
				t.Fatalf("write error = %v, want refused %t", err, row.refused)
			}
			if got := confirmedCountAt(store, "room-1", juneAt(2, 10)); got != before {
				t.Fatalf("confirmed bookings changed from %d to %d", before, got)
			}
			if got := entryStateOf(t, store, "entry-wait"); got != EntryWaiting {
				t.Fatalf("waiting entry state = %s, want waiting", got)
			}
		})
	}
}
