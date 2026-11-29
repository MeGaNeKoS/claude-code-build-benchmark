package scheduling

import "time"

var weekdayNames = [...]string{
	time.Sunday:    "sunday",
	time.Monday:    "monday",
	time.Tuesday:   "tuesday",
	time.Wednesday: "wednesday",
	time.Thursday:  "thursday",
	time.Friday:    "friday",
	time.Saturday:  "saturday",
}

func parseWeekday(name string) (time.Weekday, bool) {
	for day, candidate := range weekdayNames {
		if candidate == name {
			return time.Weekday(day), true
		}
	}
	return 0, false
}

func WeekdayName(day time.Weekday) string {
	return weekdayNames[day]
}
