package booking

import "time"

const localDateLayout = "2006-01-02"

type LocalDate struct {
	midnight time.Time
}

func ParseLocalDate(text string) (LocalDate, error) {
	parsed, err := time.Parse(localDateLayout, text)
	if err != nil {
		return LocalDate{}, ErrInvalidDate
	}
	return LocalDate{midnight: parsed}, nil
}

func onHour(start time.Time, location *time.Location) bool {
	local := start.In(location)
	return local.Minute() == 0 && local.Second() == 0 && local.Nanosecond() == 0
}

func slotOpen(hours OpeningHours, start time.Time, location *time.Location) bool {
	local := start.In(location)
	day, hasHours := hours[local.Weekday()]
	if !hasHours {
		return false
	}
	hour := Hour(local.Hour())
	return day.Open <= hour && hour < day.Close
}

func localDateOf(moment time.Time, location *time.Location) LocalDate {
	year, month, day := moment.In(location).Date()
	return LocalDate{midnight: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func (d LocalDate) addDays(days int) LocalDate {
	return LocalDate{midnight: d.midnight.AddDate(0, 0, days)}
}

func (d LocalDate) isAfter(other LocalDate) bool {
	return d.midnight.After(other.midnight)
}
