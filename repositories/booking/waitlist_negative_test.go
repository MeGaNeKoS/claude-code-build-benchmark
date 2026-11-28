package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestWaitlistWritesDoNotRunTheirDecideFunction(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t).store
	decided := false
	decide := func() error {
		decided = true
		return nil
	}

	joinErr := store.JoinWaitlist(ctx, booking.EntryJoin{
		Decide: func(booking.JoinView) error { return decide() },
	})
	_, withdrawErr := store.WithdrawEntry(ctx, booking.EntryWithdraw{
		ID:     "entry-1",
		Decide: func(current booking.WaitingEntry) (booking.WaitingEntry, error) { return current, decide() },
	})

	if !errors.Is(joinErr, ErrWaitlistNotBuilt) || !errors.Is(withdrawErr, ErrWaitlistNotBuilt) {
		t.Fatalf("join = %v, withdraw = %v, want ErrWaitlistNotBuilt for both", joinErr, withdrawErr)
	}
	if decided {
		t.Fatal("a waitlist write ran its Decide function while the waitlist is unbuilt")
	}
}
