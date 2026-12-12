package reservations

import "time"

type RoomID int64

type OpeningRange struct {
	Weekday time.Weekday
	Open    int
	Close   int
}

type RoomSpec struct {
	Name     string
	Capacity int64
	Ranges   []OpeningRange
}

type Room struct {
	ID RoomID
	RoomSpec
}

type Date struct {
	wall time.Time
}

type DayFilter struct {
	Date   Date
	RoomID *RoomID
}

type Slot struct {
	Start time.Time
	End   time.Time
}

type SlotCount struct {
	Slot
	Count int64
}

type DayRoom struct {
	Room  Room
	Slots []SlotCount
}
