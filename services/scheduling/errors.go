package scheduling

import "errors"

var (
	ErrInvalidRoomName = errors.New("room name is empty or longer than 100 characters")
	ErrInvalidCapacity = errors.New("room capacity is outside 1 to 1000")
	ErrRoomNameTaken   = errors.New("an active room already has this name")
	ErrRoomNotFound    = errors.New("no active room has this id")
)

type InvalidOpeningHoursError struct {
	Weekday string
	Reason  string
}

func (e *InvalidOpeningHoursError) Error() string {
	return e.Weekday + ": " + e.Reason
}
