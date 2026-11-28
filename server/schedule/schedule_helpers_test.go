package schedule

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"testing"
	"time"

	_ "time/tzdata"
)

const waitLimit = 5 * time.Second

type fakeClock struct {
	mutex   sync.Mutex
	now     time.Time
	waiting chan timerRequest
}

type timerRequest struct {
	wait time.Duration
	fire chan time.Time
}

func newFakeClock(now time.Time) *fakeClock {
	return &fakeClock{now: now, waiting: make(chan timerRequest)}
}

func (c *fakeClock) Now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *fakeClock) After(wait time.Duration) <-chan time.Time {
	fire := make(chan time.Time, 1)
	c.waiting <- timerRequest{wait: wait, fire: fire}
	return fire
}

func (c *fakeClock) awaitWait(t *testing.T) timerRequest {
	t.Helper()
	select {
	case request := <-c.waiting:
		return request
	case <-time.After(waitLimit):
		t.Fatalf("Run did not wait within %v", waitLimit)
		return timerRequest{}
	}
}

func (c *fakeClock) fireAt(request timerRequest, at time.Time) {
	c.mutex.Lock()
	c.now = at
	c.mutex.Unlock()
	request.fire <- at
}

type callRecorder struct {
	mutex sync.Mutex
	calls []string
}

func (r *callRecorder) job(name string, result func() error) Job {
	return Job{Name: name, Run: func(context.Context) error {
		r.mutex.Lock()
		r.calls = append(r.calls, name)
		r.mutex.Unlock()
		return result()
	}}
}

func (r *callRecorder) count(name string) int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	total := 0
	for _, call := range r.calls {
		if call == name {
			total++
		}
	}
	return total
}

func (r *callRecorder) order() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]string(nil), r.calls...)
}

func succeed() error {
	return nil
}

type syncBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(p)
}

func newRecordingLogger(output *syncBuffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func logRecords(t *testing.T, output *syncBuffer) []map[string]any {
	t.Helper()
	output.mutex.Lock()
	defer output.mutex.Unlock()
	var records []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(output.buffer.Bytes()), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		records = append(records, record)
	}
	return records
}

func startRun(ctx context.Context, deps Deps) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(ctx, deps)
	}()
	return done
}

func awaitClosed(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatalf("Run did not return within %v", waitLimit)
	}
}

func loadLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("time.LoadLocation(%q): %v", name, err)
	}
	return location
}
