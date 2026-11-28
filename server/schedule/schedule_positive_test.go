package schedule

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestRunCallsEveryJobOnceBeforeFirstWait(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(&syncBuffer{}),
		Jobs:     []Job{recorder.job("first", succeed), recorder.job("second", succeed)},
	})

	clock.awaitWait(t)

	if got, want := recorder.order(), []string{"first", "second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("calls before the first wait = %v, want %v", got, want)
	}
	cancel()
	awaitClosed(t, done)
}

func TestRunWaitsUntilTheNextTopOfHourInTheZone(t *testing.T) {
	tests := []struct {
		name string
		zone string
		now  time.Time
		want time.Duration
	}{
		{
			name: "Berlin mid-hour",
			zone: "Europe/Berlin",
			now:  time.Date(2026, 11, 29, 9, 20, 0, 0, time.UTC),
			want: 40 * time.Minute,
		},
		{
			name: "Berlin exactly on the hour",
			zone: "Europe/Berlin",
			now:  time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC),
			want: 60 * time.Minute,
		},
		{
			name: "Kolkata mid-hour",
			zone: "Asia/Kolkata",
			now:  time.Date(2026, 11, 29, 4, 50, 0, 0, time.UTC),
			want: 40 * time.Minute,
		},
		{
			name: "Berlin in the repeated autumn hour",
			zone: "Europe/Berlin",
			now:  time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC),
			want: 30 * time.Minute,
		},
		{
			name: "Berlin before the spring change",
			zone: "Europe/Berlin",
			now:  time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC),
			want: 30 * time.Minute,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			location := loadLocation(t, test.zone)
			clock := newFakeClock(test.now)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := startRun(ctx, Deps{
				Clock:    clock,
				Location: location,
				Logger:   newRecordingLogger(&syncBuffer{}),
				Jobs:     []Job{{Name: "noop", Run: func(context.Context) error { return nil }}},
			})

			request := clock.awaitWait(t)

			if request.wait != test.want {
				t.Fatalf("wait = %v, want %v", request.wait, test.want)
			}
			cancel()
			awaitClosed(t, done)
		})
	}
}

func TestRunFiringTheTimerRunsEveryJobAgainAndWaitsAnHour(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(&syncBuffer{}),
		Jobs:     []Job{recorder.job("first", succeed), recorder.job("second", succeed)},
	})
	firstWait := clock.awaitWait(t)

	clock.fireAt(firstWait, time.Date(2026, 11, 29, 11, 0, 0, 0, berlin))
	secondWait := clock.awaitWait(t)

	for _, name := range []string{"first", "second"} {
		if got := recorder.count(name); got != 2 {
			t.Fatalf("%s ran %d times, want 2", name, got)
		}
	}
	if secondWait.wait != 60*time.Minute {
		t.Fatalf("second wait = %v, want 60m", secondWait.wait)
	}
	cancel()
	awaitClosed(t, done)
}

func TestRunLogsEachFinishedJobAtDebugLevel(t *testing.T) {
	berlin := loadLocation(t, "Europe/Berlin")
	clock := newFakeClock(time.Date(2026, 11, 29, 10, 20, 0, 0, berlin))
	recorder := &callRecorder{}
	output := &syncBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := startRun(ctx, Deps{
		Clock:    clock,
		Location: berlin,
		Logger:   newRecordingLogger(output),
		Jobs:     []Job{recorder.job("first", succeed), recorder.job("second", succeed)},
	})

	clock.awaitWait(t)

	var finished []string
	for _, record := range logRecords(t, output) {
		if record["level"] == "DEBUG" && record["msg"] == "job finished" {
			finished = append(finished, record["job"].(string))
		}
	}
	if want := []string{"first", "second"}; !reflect.DeepEqual(finished, want) {
		t.Fatalf("debug records for finished jobs = %v, want %v", finished, want)
	}
	cancel()
	awaitClosed(t, done)
}
