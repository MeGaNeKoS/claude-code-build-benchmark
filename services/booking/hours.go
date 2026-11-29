package booking

import (
	"errors"
	"strings"
	"time"
)

const (
	firstOpenHour  = 0
	lastOpenHour   = 23
	firstCloseHour = 1
	lastCloseHour  = 24
)

var (
	errOpenHourRange      = errors.New("must be between 0 and 23")
	errCloseHourRange     = errors.New("must be between 1 and 24")
	errOpenNotBeforeClose = errors.New("must be before close")
)

type DayHours struct {
	Closed bool
	Open   int
	Close  int
}

type WeeklyHours [7]DayHours

func WeekdayName(day time.Weekday) string {
	return strings.ToLower(day.String())
}

func checkWeeklyHours(hours WeeklyHours) []FieldError {
	var failures []FieldError
	for index, day := range hours {
		if err := checkDayHours(day); err != nil {
			failures = append(failures, FieldError{Field: openingHoursField + "." + WeekdayName(time.Weekday(index)), Reason: err.Error()})
		}
	}
	return failures
}

func checkDayHours(day DayHours) error {
	if day.Closed {
		return nil
	}
	if day.Open < firstOpenHour || day.Open > lastOpenHour {
		return errOpenHourRange
	}
	if day.Close < firstCloseHour || day.Close > lastCloseHour {
		return errCloseHourRange
	}
	if day.Open >= day.Close {
		return errOpenNotBeforeClose
	}
	return nil
}
