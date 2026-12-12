package reservations

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const hoursPerDay = 24

func ParseRoomID(raw string) (RoomID, error) {
	id, err := parsePositiveID(raw)
	if err != nil {
		return 0, invalidField("room_id", "positive_integer", "Enter a positive room ID.")
	}
	return RoomID(id), nil
}

func parsePositiveID(raw string) (int64, error) {
	id, err := strconv.ParseUint(raw, 10, 63)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid positive ID")
	}
	return int64(id), nil
}

func NewRoomSpec(spec RoomSpec) (RoomSpec, error) {
	var fields []FieldError
	if strings.TrimSpace(spec.Name) == "" {
		fields = append(fields, FieldError{Field: "name", Code: "required", Detail: "Enter a room name."})
	}
	if spec.Capacity <= 0 {
		fields = append(fields, FieldError{Field: "capacity", Code: "positive_integer", Detail: "Set capacity to a positive integer."})
	}
	rangeFields := validateRanges(spec.Ranges)
	fields = append(fields, rangeFields...)
	if len(fields) > 0 {
		return RoomSpec{}, &ValidationError{Fields: fields}
	}
	spec.Ranges = slices.Clone(spec.Ranges)
	slices.SortFunc(spec.Ranges, compareRanges)
	if hasRangeOverlap(spec.Ranges) {
		return RoomSpec{}, invalidField("ranges", "overlap", "Enter nonoverlapping opening ranges for each weekday.")
	}
	return spec, nil
}

func validateRanges(ranges []OpeningRange) []FieldError {
	if ranges == nil {
		return []FieldError{{Field: "ranges", Code: "required", Detail: "Enter the weekly ranges array. Use an empty array for closure."}}
	}
	var fields []FieldError
	for i, opening := range ranges {
		name := fmt.Sprintf("ranges[%d]", i)
		if opening.Weekday < time.Sunday || opening.Weekday > time.Saturday {
			fields = append(fields, FieldError{Field: name + ".weekday", Code: "weekday", Detail: "Use 0 for Sunday through 6 for Saturday."})
		}
		if opening.Open < 0 || opening.Open >= opening.Close || opening.Close > hoursPerDay {
			fields = append(fields, FieldError{Field: name, Code: "hours", Detail: "Use whole hours with 0 <= open < close <= 24."})
		}
	}
	return fields
}

func compareRanges(a, b OpeningRange) int {
	if a.Weekday != b.Weekday {
		return int(a.Weekday - b.Weekday)
	}
	return a.Open - b.Open
}

func hasRangeOverlap(ranges []OpeningRange) bool {
	for i := 1; i < len(ranges); i++ {
		if ranges[i-1].Weekday == ranges[i].Weekday && ranges[i].Open < ranges[i-1].Close {
			return true
		}
	}
	return false
}
