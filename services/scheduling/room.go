package scheduling

import (
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxRoomNameRunes   = 100
	minCapacity        = 1
	maxCapacity        = 1000
	firstHour          = 0
	lastHour           = 24
	maxWeekdayKeyRunes = 32
)

type RoomID int64

type RoomName string

type Capacity int

type HourRange struct {
	Open  int
	Close int
}

type OpeningHours map[time.Weekday]HourRange

type RoomStatus string

const (
	RoomActive  RoomStatus = "active"
	RoomDeleted RoomStatus = "deleted"
)

type Room struct {
	ID       RoomID
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
	Status   RoomStatus
}

type RoomSpecRequest struct {
	Name     string
	Capacity int
	Hours    map[string]HourRange
}

type RoomSpec struct {
	Name     RoomName
	Capacity Capacity
	Hours    OpeningHours
}

var weekdaysByName = map[string]time.Weekday{
	"sunday":    time.Sunday,
	"monday":    time.Monday,
	"tuesday":   time.Tuesday,
	"wednesday": time.Wednesday,
	"thursday":  time.Thursday,
	"friday":    time.Friday,
	"saturday":  time.Saturday,
}

func NewRoomSpec(request RoomSpecRequest) (RoomSpec, error) {
	name, err := parseRoomName(request.Name)
	if err != nil {
		return RoomSpec{}, err
	}
	capacity, err := parseCapacity(request.Capacity)
	if err != nil {
		return RoomSpec{}, err
	}
	hours, err := parseOpeningHours(request.Hours)
	if err != nil {
		return RoomSpec{}, err
	}
	return RoomSpec{Name: name, Capacity: capacity, Hours: hours}, nil
}

func parseRoomName(raw string) (RoomName, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxRoomNameRunes {
		return "", ErrInvalidRoomName
	}
	return RoomName(trimmed), nil
}

func parseCapacity(raw int) (Capacity, error) {
	if raw < minCapacity || raw > maxCapacity {
		return 0, ErrInvalidCapacity
	}
	return Capacity(raw), nil
}

func parseOpeningHours(raw map[string]HourRange) (OpeningHours, error) {
	hours := make(OpeningHours, len(raw))
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		day, err := parseWeekday(key)
		if err != nil {
			return nil, err
		}
		span := raw[key]
		if err := checkHourRange(key, span); err != nil {
			return nil, err
		}
		hours[day] = span
	}
	return hours, nil
}

func parseWeekday(key string) (time.Weekday, error) {
	day, found := weekdaysByName[key]
	if !found {
		return 0, &InvalidOpeningHoursError{Weekday: boundedWeekdayKey(key), Reason: "is not a lowercase English weekday name"}
	}
	return day, nil
}

func boundedWeekdayKey(key string) string {
	runes := []rune(key)
	if len(runes) > maxWeekdayKeyRunes {
		return string(runes[:maxWeekdayKeyRunes])
	}
	return key
}

func checkHourRange(key string, span HourRange) error {
	if span.Open < firstHour || span.Close > lastHour {
		return &InvalidOpeningHoursError{Weekday: key, Reason: "hours must be from 0 to 24"}
	}
	if span.Open >= span.Close {
		return &InvalidOpeningHoursError{Weekday: key, Reason: "the opening hour must be before the closing hour"}
	}
	return nil
}

func WeekdayName(day time.Weekday) string {
	return strings.ToLower(day.String())
}
