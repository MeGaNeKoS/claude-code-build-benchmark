package scheduling

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxRoomNameCharacters   = 100
	minCapacity             = 1
	maxCapacity             = 500
	minHour                 = 0
	maxHour                 = 24
	openingHours            = "opening_hours"
	openingHoursField       = openingHours + "."
	maxWeekdayKeyCharacters = 9
)

type RoomID int64

type RoomName string

type Capacity int

type HourRange struct {
	Open  int
	Close int
}

type OpeningHours map[time.Weekday]HourRange

type Room struct {
	ID       RoomID
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
}

type RoomInput struct {
	Name     string
	Capacity int
	Hours    map[string]*HourRange
}

type NewRoom struct {
	Name      RoomName
	NameKey   string
	Capacity  Capacity
	Hours     OpeningHours
	CreatedAt time.Time
}

func parseRoom(input RoomInput) (RoomName, Capacity, OpeningHours, error) {
	name, nameErr := parseRoomName(input.Name)
	capacity, capacityErr := parseCapacity(input.Capacity)
	hours, hoursErr := parseOpeningHours(input.Hours)
	return name, capacity, hours, collectProblems(nameErr, capacityErr, hoursErr)
}

func parseRoomName(raw string) (RoomName, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 {
		return "", FieldProblem{Field: "name", Reason: "must not be empty"}
	}
	if length > maxRoomNameCharacters {
		return "", FieldProblem{Field: "name", Reason: fmt.Sprintf("must be at most %d characters", maxRoomNameCharacters)}
	}
	return RoomName(trimmed), nil
}

func parseCapacity(raw int) (Capacity, error) {
	if raw < minCapacity || raw > maxCapacity {
		return 0, FieldProblem{Field: "capacity", Reason: fmt.Sprintf("must be from %d to %d", minCapacity, maxCapacity)}
	}
	return Capacity(raw), nil
}

func parseOpeningHours(raw map[string]*HourRange) (OpeningHours, error) {
	hours := OpeningHours{}
	var problems []FieldProblem
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		day, known := parseWeekday(key)
		if !known {
			problems = append(problems, unknownDayProblem(key))
			continue
		}
		hourRange := raw[key]
		if hourRange == nil {
			continue
		}
		if reason := hourRangeProblem(*hourRange); reason != "" {
			problems = append(problems, FieldProblem{Field: openingHoursField + key, Reason: reason})
			continue
		}
		hours[day] = *hourRange
	}
	if len(problems) > 0 {
		return nil, &InvalidInputError{Problems: problems}
	}
	return hours, nil
}

func unknownDayProblem(key string) FieldProblem {
	if utf8.RuneCountInString(key) > maxWeekdayKeyCharacters {
		return FieldProblem{Field: openingHours, Reason: "a key is not a lowercase weekday name"}
	}
	return FieldProblem{Field: openingHoursField + key, Reason: "key must be a lowercase weekday name"}
}

func hourRangeProblem(hourRange HourRange) string {
	if hourRange.Open < minHour || hourRange.Open > maxHour || hourRange.Close < minHour || hourRange.Close > maxHour {
		return fmt.Sprintf("hours must be from %d to %d", minHour, maxHour)
	}
	if hourRange.Open >= hourRange.Close {
		return "open must be before close"
	}
	return ""
}

func collectProblems(errs ...error) error {
	var problems []FieldProblem
	for _, err := range errs {
		var invalid *InvalidInputError
		var problem FieldProblem
		switch {
		case errors.As(err, &invalid):
			problems = append(problems, invalid.Problems...)
		case errors.As(err, &problem):
			problems = append(problems, problem)
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return &InvalidInputError{Problems: problems}
}

func roomNameKey(name RoomName) string {
	return strings.ToLower(string(name))
}

type SlotCount struct {
	Slot      SlotStart
	Confirmed int
}

func firstStrandedSlot(counts []SlotCount, capacity Capacity, hours OpeningHours, location *time.Location) (SlotStart, bool) {
	for _, count := range counts {
		if count.Confirmed > int(capacity) {
			return count.Slot, true
		}
		if count.Confirmed > 0 && !isWithinOpeningHours(hours, count.Slot, location) {
			return count.Slot, true
		}
	}
	return SlotStart{}, false
}
