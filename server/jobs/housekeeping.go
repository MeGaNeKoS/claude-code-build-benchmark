package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

type HousekeepingConfig struct {
	Accounts   *accounts.Service
	Scheduling *scheduling.Service
	Now        func() time.Time
	After      func(time.Duration) <-chan time.Time
	Logger     *slog.Logger
}

type Housekeeping struct {
	accounts   *accounts.Service
	scheduling *scheduling.Service
	now        func() time.Time
	after      func(time.Duration) <-chan time.Time
	logger     *slog.Logger
}

type housekeepingCounts struct {
	expiredEntries  int64
	deletedSessions int64
	deletedFailures int64
}

func NewHousekeeping(config HousekeepingConfig) *Housekeeping {
	return &Housekeeping{
		accounts:   config.Accounts,
		scheduling: config.Scheduling,
		now:        config.Now,
		after:      config.After,
		logger:     config.Logger,
	}
}

func (h *Housekeeping) Run(ctx context.Context) {
	h.runOnce(ctx)
	for {
		now := h.now()
		wait := h.scheduling.NextSlotBoundary(now).Sub(now)
		select {
		case <-ctx.Done():
			h.logger.Info("housekeeping job stopped")
			return
		case <-h.after(wait):
			h.runOnce(ctx)
		}
	}
}

func (h *Housekeeping) runOnce(ctx context.Context) {
	expired, expiredErr := h.scheduling.ExpireStartedWaiting(ctx)
	sessions, sessionsErr := h.accounts.DeleteExpiredSessions(ctx)
	failures, failuresErr := h.accounts.DeleteStaleSignInFailures(ctx)
	counts := housekeepingCounts{expiredEntries: expired, deletedSessions: sessions, deletedFailures: failures}

	h.logStepError(ctx, "expire started waiting entries", expiredErr)
	h.logStepError(ctx, "delete expired sessions", sessionsErr)
	h.logStepError(ctx, "delete stale sign in failures", failuresErr)
	h.logRunSummary(ctx, counts)
}

func (h *Housekeeping) logStepError(ctx context.Context, step string, err error) {
	if err == nil {
		return
	}
	if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		h.logger.Info("housekeeping step stopped", "step", step)
		return
	}
	h.logger.Error("housekeeping step failed", "step", step, "cause", err)
}

func (h *Housekeeping) logRunSummary(ctx context.Context, counts housekeepingCounts) {
	message := "housekeeping run finished"
	if ctx.Err() != nil {
		message = "housekeeping run stopped"
	}
	h.logger.Info(message,
		"expired_entries", counts.expiredEntries,
		"deleted_sessions", counts.deletedSessions,
		"deleted_failures", counts.deletedFailures,
	)
}
