package booking

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxRoomNameRunes  = 100
	minCapacity       = 1
	maxCapacity       = 500
	roomNameField     = "name"
	capacityField     = "capacity"
	openingHoursField = "opening_hours"
)

var (
	errRoomNameLength = fmt.Errorf("must be between 1 and %d characters", maxRoomNameRunes)
	errCapacityRange  = errors.New("must be between 1 and 500")
)

type RoomID int64

type Room struct {
	ID       RoomID
	Name     string
	Capacity int
	Hours    WeeklyHours
}

type RoomInput struct {
	Name     string
	Capacity int
	Hours    WeeklyHours
}

func CheckRoomInput(input RoomInput) error {
	_, err := checkRoomInput(input)
	return err
}

func checkRoomInput(input RoomInput) (RoomInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	failures := checkRoomName(input.Name)
	failures = append(failures, checkCapacity(input.Capacity)...)
	failures = append(failures, checkWeeklyHours(input.Hours)...)
	if len(failures) > 0 {
		return RoomInput{}, &ValidationError{Fields: failures}
	}
	return input, nil
}

func checkRoomName(name string) []FieldError {
	length := utf8.RuneCountInString(name)
	if length == 0 || length > maxRoomNameRunes {
		return []FieldError{{Field: roomNameField, Reason: errRoomNameLength.Error()}}
	}
	return nil
}

func checkCapacity(capacity int) []FieldError {
	if capacity < minCapacity || capacity > maxCapacity {
		return []FieldError{{Field: capacityField, Reason: errCapacityRange.Error()}}
	}
	return nil
}

func roomNameKey(name string) string {
	return strings.ToLower(name)
}
