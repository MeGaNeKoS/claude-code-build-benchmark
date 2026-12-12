package reservations

import (
	"regexp"
	"time"
)

var slotTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func ParseBookingID(raw string) (BookingID, error) {
	id, err := parsePositiveID(raw)
	if err != nil {
		return 0, invalidField("booking_id", "positive_integer", "Enter a positive booking ID.")
	}
	return BookingID(id), nil
}

func NewSlotRequest(id RoomID, start string) (SlotRequest, error) {
	var fields []FieldError
	if id <= 0 {
		fields = append(fields, FieldError{Field: "room_id", Code: "positive_integer", Detail: "Enter a positive room ID."})
	}
	instant, err := time.Parse(time.RFC3339, start)
	if err != nil || !slotTimestamp.MatchString(start) {
		fields = append(fields, FieldError{Field: "start", Code: "timestamp", Detail: "Enter a start in RFC 3339 form with an offset."})
	}
	if len(fields) > 0 {
		return SlotRequest{}, &ValidationError{Fields: fields}
	}
	return SlotRequest{RoomID: id, Start: instant}, nil
}
