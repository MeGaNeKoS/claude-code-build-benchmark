package booking

import (
	"context"
	"time"
)

const maxExportDays = 366

type ExportFilter struct {
	From, To string
	RoomID   int64
}

type Selection struct {
	Earliest, Until time.Time
	RoomID          int64
}

type ExportRow struct {
	Reservation
	RoomName, Email string
}

func (s *Service) Export(ctx context.Context, filter ExportFilter, write func(ExportRow) error) error {
	from, err := time.Parse(time.DateOnly, filter.From)
	if err != nil {
		return invalid("from", "invalid_date", "Provide a start date in YYYY-MM-DD format.")
	}
	to, err := time.Parse(time.DateOnly, filter.To)
	if err != nil {
		return invalid("to", "invalid_date", "Provide an end date in YYYY-MM-DD format.")
	}
	if to.Before(from) || !to.Before(from.AddDate(0, 0, maxExportDays)) {
		return invalid("to", "invalid_range", "Choose 1 to 366 consecutive dates starting at from.")
	}
	selection := Selection{Earliest: from.AddDate(0, 0, -1), Until: to.AddDate(0, 0, 2), RoomID: filter.RoomID}
	return s.store.View(ctx, func(r Reader) error {
		return r.Export(selection, func(row ExportRow) error {
			row.localize(s.zone)
			date := localDate(row.Start)
			if date.Before(from) || date.After(to) {
				return nil
			}
			return write(row)
		})
	})
}
