package booking

import (
	"strings"
	"time"
)

const (
	firstHour Hour = 0
	lastHour  Hour = 24
)

var weekdaysInOrder = []time.Weekday{
	time.Monday,
	time.Tuesday,
	time.Wednesday,
	time.Thursday,
	time.Friday,
	time.Saturday,
	time.Sunday,
}

type Hour int

type DayHours struct {
	Open, Close Hour
}

type OpeningHours map[time.Weekday]DayHours

func checkOpeningHours(hours OpeningHours) []FieldProblem {
	var problems []FieldProblem
	for _, day := range weekdaysInOrder {
		dayHours, present := hours[day]
		if present && !dayHours.isValid() {
			problems = append(problems, FieldProblem{Field: openingHoursField(day), Code: codeInvalidHours})
		}
	}
	return problems
}

func (h DayHours) isValid() bool {
	return firstHour <= h.Open && h.Open < h.Close && h.Close <= lastHour
}

func openingHoursField(day time.Weekday) string {
	return fieldOpeningHours + "." + strings.ToLower(day.String())
}
