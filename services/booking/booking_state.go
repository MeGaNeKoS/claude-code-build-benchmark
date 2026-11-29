package booking

import "errors"

type bookingEvent int

const (
	eventCancel bookingEvent = iota + 1
	eventReschedule
)

var (
	errUnknownBookingStatus = errors.New("unknown booking status")
	errUnknownBookingEvent  = errors.New("unknown booking event")
)

func nextBookingStatus(current BookingStatus, event bookingEvent) (BookingStatus, error) {
	if !isKnownBookingEvent(event) {
		return "", errUnknownBookingEvent
	}
	switch current {
	case StatusConfirmed:
		if event == eventCancel {
			return StatusCancelled, nil
		}
		return StatusConfirmed, nil
	case StatusCancelled:
		return "", ErrBookingCancelled
	default:
		return "", errUnknownBookingStatus
	}
}

func isKnownBookingEvent(event bookingEvent) bool {
	return event == eventCancel || event == eventReschedule
}
