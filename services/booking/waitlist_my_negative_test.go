package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestMyWaitlistEntriesRefusesBadRangeWithoutReadingTheStore(t *testing.T) {
	rows := []struct {
		name string
		from string
		to   string
		code string
	}{
		{"to before from", "2026-06-05", "2026-06-04", codeBeforeFrom},
		{"367 days", "2026-06-01", "2027-06-03", codeRangeTooLong},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			store := myEntriesStore()
			member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
			service := rigWithEmails(store, &fakeEmails{}, mustParseInstant(t, joinNowText))
			from := mustLocalDate(t, row.from)
			to := mustLocalDate(t, row.to)

			_, err := service.MyWaitlistEntries(context.Background(), member, &from, &to)
			var validation *ValidationError
			if !errors.As(err, &validation) || !hasOnlyProblem(validation, fieldTo, row.code) {
				t.Fatalf("MyWaitlistEntries error = %v, want ValidationError on to with %s", err, row.code)
			}
			if store.entriesOfCalls != 0 {
				t.Fatalf("store was read %d times for a refused range", store.entriesOfCalls)
			}
		})
	}
}
