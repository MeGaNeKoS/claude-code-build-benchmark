package booking

import "time"

type SlotQueue struct {
	Room      Room
	Start     time.Time
	Confirmed int
	Waiting   []QueuedEntry
}

type QueuedEntry struct {
	Entry        WaitingEntry
	HoldsHour    bool
	OtherWaiting []WaitingEntry
}

type Promotion struct {
	Bookings []Booking
	Ended    []WaitingEntry
}

type promotionClock struct {
	at    time.Time
	newID func() string
}

type promotionRequest struct {
	queue    SlotQueue
	capacity int
	clock    promotionClock
}

func promoteQueues(queues []SlotQueue, capacity int, clock promotionClock) (Promotion, error) {
	var promotion Promotion
	for _, queue := range queues {
		next, err := promote(promotionRequest{queue: queue, capacity: capacity, clock: clock})
		if err != nil {
			return Promotion{}, err
		}
		promotion.Bookings = append(promotion.Bookings, next.Bookings...)
		promotion.Ended = append(promotion.Ended, next.Ended...)
	}
	return promotion, nil
}

type settlement struct {
	ended   []WaitingEntry
	booked  bool
	booking Booking
}

func promote(request promotionRequest) (Promotion, error) {
	var promotion Promotion
	free := request.capacity - request.queue.Confirmed
	for _, queued := range request.queue.Waiting {
		if free <= 0 {
			break
		}
		next, err := settleEntry(queued, request)
		if err != nil {
			return Promotion{}, err
		}
		promotion.Ended = append(promotion.Ended, next.ended...)
		if next.booked {
			promotion.Bookings = append(promotion.Bookings, next.booking)
			free--
		}
	}
	return promotion, nil
}

func settleEntry(queued QueuedEntry, request promotionRequest) (settlement, error) {
	if queued.HoldsHour {
		dropped, err := endEntry(queued.Entry, EntryDropped, request.clock.at)
		if err != nil {
			return settlement{}, err
		}
		return settlement{ended: []WaitingEntry{dropped}}, nil
	}
	return promoteEntry(queued, request)
}

func promoteEntry(queued QueuedEntry, request promotionRequest) (settlement, error) {
	promoted, err := endEntry(queued.Entry, EntryPromoted, request.clock.at)
	if err != nil {
		return settlement{}, err
	}
	others, err := dropEntries(queued.OtherWaiting, request.clock.at)
	if err != nil {
		return settlement{}, err
	}
	booking := newBooking(BookingID(request.clock.newID()), queued.Entry.Account, request.queue.Room.ID, request.queue.Start, request.clock.at)
	return settlement{ended: append([]WaitingEntry{promoted}, others...), booked: true, booking: booking}, nil
}
