package booking

import (
	"time"
)

const horizonDays = 30

type Slot struct {
	RoomID int64
	Start  time.Time
}

func (slot Slot) End() time.Time { return slot.Start.Add(time.Hour) }

func wholeHour(t time.Time) bool { return t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 }

func onGrid(t time.Time) bool { return wholeHour(t) && wholeHour(t.Add(time.Hour)) }

func (room Room) open(start time.Time) bool {
	day := (int(start.Weekday())+6)%7 + 1
	for _, h := range room.Hours {
		if day == h.Weekday && start.Hour() >= h.Start && start.Hour() < h.End {
			return true
		}
	}
	return false
}

func localDate(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func (s *Service) dayStarts(date time.Time) []time.Time {
	const day = 24 * time.Hour
	starts := make([]time.Time, 0, 25)
	limit := date.Add(2 * day)
	for cursor := date.Add(-day).In(s.zone); cursor.Before(limit); {
		_, end := cursor.ZoneBounds()
		if end.IsZero() || end.After(limit) {
			end = limit
		}
		_, offset := cursor.Zone()
		for hour := range 24 {
			instant := date.Add(time.Duration(hour)*time.Hour - time.Duration(offset)*time.Second).In(s.zone)
			if !instant.Before(cursor) && instant.Before(end) && onGrid(instant) {
				starts = append(starts, instant)
			}
		}
		cursor = end.In(s.zone)
	}
	return starts
}

func (s *Service) ParseStart(raw string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil || len(raw) < len("2006-01-02T15:04:05Z") || raw[13] != ':' {
		return time.Time{}, invalid("start", "invalid_start", "Provide a full RFC 3339 timestamp with its UTC offset.")
	}
	local := t.In(s.zone)
	_, given := t.Zone()
	_, actual := local.Zone()
	if given != actual {
		return time.Time{}, invalid("start", "invalid_offset", "Use a valid local time and offset for "+s.zone.String()+".")
	}
	if !onGrid(local) {
		return time.Time{}, invalid("start", "off_grid", "A slot must start and end on the hour.")
	}
	return local, nil
}

func checkWindow(start, now time.Time) error {
	if !start.After(now) {
		return conflict("slot_started", "This slot has already started.")
	}
	if localDate(start).After(localDate(now.In(start.Location())).AddDate(0, 0, horizonDays)) {
		return invalid("start", "outside_window", "Choose a date no more than 30 days ahead.")
	}
	return nil
}
