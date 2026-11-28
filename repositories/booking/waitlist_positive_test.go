package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestWaitlistMethodsReturnNotBuiltWhileTheWaitlistIsUnbuilt(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t).store
	from := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)

	_, withdrawErr := store.WithdrawEntry(ctx, booking.EntryWithdraw{ID: "entry-1"})
	_, listErr := store.EntriesOf(ctx, accounts.AccountID("account-1"), from, from)

	cases := []struct {
		method string
		err    error
	}{
		{"JoinWaitlist", store.JoinWaitlist(ctx, booking.EntryJoin{})},
		{"WithdrawEntry", withdrawErr},
		{"EntriesOf", listErr},
	}
	for _, testCase := range cases {
		t.Run(testCase.method, func(t *testing.T) {
			if !errors.Is(testCase.err, ErrWaitlistNotBuilt) {
				t.Fatalf("%s = %v, want ErrWaitlistNotBuilt", testCase.method, testCase.err)
			}
		})
	}
}
