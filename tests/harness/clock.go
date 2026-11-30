package harness

import (
	"sync"
	"time"
)

var clockStart = time.Date(2027, time.January, 4, 8, 0, 0, 0, time.FixedZone("CET", 60*60))

type Clock struct {
	mu        sync.Mutex
	now       time.Time
	durations []time.Duration
	timers    []chan time.Time
	requested chan struct{}
}

func NewClock() *Clock {
	return &Clock{now: clockStart, requested: make(chan struct{}, 1)}
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Advance(by time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(by)
}

func (c *Clock) After(duration time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	timer := make(chan time.Time, 1)
	c.durations = append(c.durations, duration)
	c.timers = append(c.timers, timer)
	select {
	case c.requested <- struct{}{}:
	default:
	}
	return timer
}

func (c *Clock) Durations() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]time.Duration(nil), c.durations...)
}

func (c *Clock) FireTimer(index int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.timers[index] <- c.now
}
