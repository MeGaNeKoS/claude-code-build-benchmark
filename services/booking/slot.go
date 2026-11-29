package booking

import "time"

const SlotLength = time.Hour

type Slot struct {
	start time.Time
}

func NewSlot(start time.Time, location *time.Location) (Slot, error) {
	local := start.In(location)
	if local.Minute() != 0 || local.Second() != 0 || local.Nanosecond() != 0 {
		return Slot{}, ErrStartNotOnTheHour
	}
	return Slot{start: start.UTC()}, nil
}

func SlotAt(unixSeconds int64) Slot {
	return Slot{start: time.Unix(unixSeconds, 0).UTC()}
}

func (s Slot) Start() time.Time {
	return s.start
}

func (s Slot) End() time.Time {
	return s.start.Add(SlotLength)
}

func (s Slot) UnixStart() int64 {
	return s.start.Unix()
}
