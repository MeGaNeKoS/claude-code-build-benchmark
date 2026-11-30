package harness

import (
	"context"
	"testing"
	"time"
)

const (
	housekeepingWaitLimit = 10 * time.Second
	housekeepingRunLine   = "housekeeping run finished"
	housekeepingStopLine  = "housekeeping job stopped"
	logMessageKey         = "msg"
	expiredEntriesKey     = "expired_entries"
	deletedSessionsKey    = "deleted_sessions"
	deletedFailuresKey    = "deleted_failures"
)

type HousekeepingRun struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type RunSummary struct {
	ExpiredEntries  int64
	DeletedSessions int64
	DeletedFailures int64
}

func (i *Instance) StartHousekeeping(t *testing.T) *HousekeepingRun {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	run := &HousekeepingRun{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(run.done)
		i.Program.Housekeeping.Run(ctx)
	}()
	t.Cleanup(func() { run.Stop(t) })
	return run
}

func (r *HousekeepingRun) Stop(t *testing.T) {
	t.Helper()
	r.cancel()
	deadline := time.NewTimer(housekeepingWaitLimit)
	defer deadline.Stop()
	select {
	case <-r.done:
	case <-deadline.C:
		t.Fatalf("housekeeping job did not return within %v", housekeepingWaitLimit)
	}
}

func (i *Instance) WaitForTimerRequests(t *testing.T, count int) []time.Duration {
	t.Helper()
	deadline := time.NewTimer(housekeepingWaitLimit)
	defer deadline.Stop()
	for {
		durations := i.Clock.Durations()
		if len(durations) >= count {
			return durations
		}
		select {
		case <-i.Clock.requested:
		case <-deadline.C:
			t.Fatalf("job asked for %d timers, want %d, within %v", len(durations), count, housekeepingWaitLimit)
		}
	}
}

func (i *Instance) WaitForRunSummaries(t *testing.T, count int) []RunSummary {
	t.Helper()
	deadline := time.NewTimer(housekeepingWaitLimit)
	defer deadline.Stop()
	for {
		summaries := i.RunSummaries(t)
		if len(summaries) >= count {
			return summaries
		}
		select {
		case <-i.Logs.written:
		case <-deadline.C:
			t.Fatalf("housekeeping logged %d runs, want %d, within %v", len(summaries), count, housekeepingWaitLimit)
		}
	}
}

func (i *Instance) RunSummaries(t *testing.T) []RunSummary {
	t.Helper()
	var summaries []RunSummary
	for _, entry := range i.Logs.Entries(t) {
		if entry[logMessageKey] == housekeepingRunLine {
			summaries = append(summaries, runSummaryOf(t, entry))
		}
	}
	return summaries
}

func (i *Instance) LogMessageCount(t *testing.T, message string) int {
	t.Helper()
	count := 0
	for _, entry := range i.Logs.Entries(t) {
		if entry[logMessageKey] == message {
			count++
		}
	}
	return count
}

func runSummaryOf(t *testing.T, entry map[string]any) RunSummary {
	t.Helper()
	return RunSummary{
		ExpiredEntries:  countField(t, entry, expiredEntriesKey),
		DeletedSessions: countField(t, entry, deletedSessionsKey),
		DeletedFailures: countField(t, entry, deletedFailuresKey),
	}
}

func countField(t *testing.T, entry map[string]any, key string) int64 {
	t.Helper()
	value, ok := entry[key].(float64)
	if !ok {
		t.Fatalf("log line has no numeric %s: %v", key, entry)
	}
	return int64(value)
}
