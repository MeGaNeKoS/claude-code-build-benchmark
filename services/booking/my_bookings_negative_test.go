package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/accounts"
)

func TestMyBookingsRefusesBadRangeWithoutReadingTheStore(t *testing.T) {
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
			store := myBookingsStore()
			member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
			service := rigWithEmails(store, &fakeEmails{}, mustParseInstant(t, "2026-06-01T07:30:00Z"))
			from := mustLocalDate(t, row.from)
			to := mustLocalDate(t, row.to)

			_, err := service.MyBookings(context.Background(), member, &from, &to)
			var validation *ValidationError
			if !errors.As(err, &validation) || !hasOnlyProblem(validation, fieldTo, row.code) {
				t.Fatalf("MyBookings error = %v, want ValidationError on to with %s", err, row.code)
			}
			if store.bookingsOfCalls != 0 {
				t.Fatalf("store was read %d times for a refused range", store.bookingsOfCalls)
			}
		})
	}
}
