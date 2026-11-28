package schedule

import (
	"context"
	"log/slog"
	"time"
)

const localOffsetStep = time.Minute

type Clock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now()
}

func (SystemClock) After(wait time.Duration) <-chan time.Time {
	return time.After(wait)
}

type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

type Deps struct {
	Clock    Clock
	Location *time.Location
	Logger   *slog.Logger
	Jobs     []Job
}

func Run(ctx context.Context, deps Deps) {
	for {
		if ctx.Err() != nil {
			return
		}
		runJobs(ctx, deps.Logger, deps.Jobs)
		wait := untilNextTopOfHour(deps.Clock.Now(), deps.Location)
		select {
		case <-ctx.Done():
			return
		case <-deps.Clock.After(wait):
		}
	}
}

func runJobs(ctx context.Context, logger *slog.Logger, jobs []Job) {
	for _, job := range jobs {
		if err := job.Run(ctx); err != nil {
			logger.Error("job failed", "job", job.Name, "error", err)
		} else {
			logger.Debug("job finished", "job", job.Name)
		}
	}
}

func untilNextTopOfHour(now time.Time, location *time.Location) time.Duration {
	candidate := now.Truncate(localOffsetStep).Add(localOffsetStep)
	for !isTopOfHour(candidate.In(location)) {
		candidate = candidate.Add(localOffsetStep)
	}
	return candidate.Sub(now)
}

func isTopOfHour(local time.Time) bool {
	return local.Minute() == 0 && local.Second() == 0 && local.Nanosecond() == 0
}
