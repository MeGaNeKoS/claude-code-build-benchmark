package schedule

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errJobCause = errors.New("job cause")

func TestRunLogsFailedJobAndKeepsRoundsGoing(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	output := &syncBuffer{}
	failedOnce := false
	failingFirst := func() error {
		if failedOnce {
			return nil
		}
		failedOnce = true
		return errJobCause
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(output),
		Jobs:     []Job{recorder.job("first", failingFirst), recorder.job("second", succeed)},
	})
	firstWait := clock.awaitWait(t)

	clock.fireAt(firstWait, time.Date(2026, 11, 29, 11, 0, 0, 0, berlin))
	clock.awaitWait(t)

	if got := recorder.count("first"); got != 2 {
		t.Fatalf("first ran %d times, want 2", got)
	}
	if got := recorder.count("second"); got != 2 {
		t.Fatalf("second ran %d times, want 2", got)
	}
	var errorRecords []map[string]any
	for _, record := range logRecords(t, output) {
		if record["level"] == "ERROR" {
			errorRecords = append(errorRecords, record)
		}
	}
	if len(errorRecords) != 1 {
		t.Fatalf("error records = %d, want 1: %v", len(errorRecords), errorRecords)
	}
	if errorRecords[0]["job"] != "first" || errorRecords[0]["error"] != errJobCause.Error() {
		t.Fatalf("error record = %v, want job first with cause %q", errorRecords[0], errJobCause)
	}
	cancel()
	awaitClosed(t, done)
}

func TestRunReturnsWhenContextEndsDuringWait(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(&syncBuffer{}),
		Jobs:     []Job{recorder.job("first", succeed)},
	})
	clock.awaitWait(t)

	cancel()

	awaitClosed(t, done)
	if got := recorder.count("first"); got != 1 {
		t.Fatalf("first ran %d times, want 1", got)
	}
}

func TestRunStartsNoRoundWhenContextAlreadyEnded(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(&syncBuffer{}),
		Jobs:     []Job{recorder.job("first", succeed)},
	})

	awaitClosed(t, done)
	if got := recorder.count("first"); got != 0 {
		t.Fatalf("first ran %d times after the context ended, want 0", got)
	}
}
