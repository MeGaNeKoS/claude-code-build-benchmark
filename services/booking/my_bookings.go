package booking

import (
	"context"

	"roombooking/services/accounts"
)

const (
	defaultRangeDays = 30
	maxRangeDays     = 366
)

func (s *Service) MyBookings(ctx context.Context, caller accounts.Caller, from, to *LocalDate) ([]BookingListing, error) {
	first, last, err := bookingRange(localDateOf(s.now(), s.location), from, to)
	if err != nil {
		return nil, err
	}
	return s.store.BookingsOf(ctx, caller.ID, first.startIn(s.location), last.addDays(1).startIn(s.location))
}

func bookingRange(today LocalDate, from, to *LocalDate) (LocalDate, LocalDate, error) {
	first := rangeStart(today, from)
	last := rangeEnd(first, to)
	if err := checkRange(first, last); err != nil {
		return LocalDate{}, LocalDate{}, err
	}
	return first, last, nil
}

func rangeStart(today LocalDate, from *LocalDate) LocalDate {
	if from == nil {
		return today
	}
	return *from
}

func rangeEnd(first LocalDate, to *LocalDate) LocalDate {
	if to == nil {
		return first.addDays(defaultRangeDays)
	}
	return *to
}

func checkRange(first, last LocalDate) error {
	if first.isAfter(last) {
		return rangeProblem(codeBeforeFrom)
	}
	if first.daysUntil(last) > maxRangeDays {
		return rangeProblem(codeRangeTooLong)
	}
	return nil
}

func rangeProblem(code string) error {
	return &ValidationError{Fields: []FieldProblem{{Field: fieldTo, Code: code}}}
}
