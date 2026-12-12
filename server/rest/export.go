package rest

import (
	"encoding/csv"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

const csvFlushRows = 64

func (s *Server) exportBookings(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	filter, err := readExportFilter(r)
	if err != nil {
		return err
	}
	stream := bookingCSV{response: w}
	if err := s.reservations.Export(r.Context(), principal.Actor, filter, stream.writeBooking); err != nil {
		return reservationProblem(err)
	}
	return stream.finish()
}

func readExportFilter(r *http.Request) (reservations.ExportFilter, error) {
	query, err := readQuery(r, "from", "to", "room_id")
	if err != nil {
		return reservations.ExportFilter{}, err
	}
	id, err := queryRoomID(query)
	if err != nil {
		return reservations.ExportFilter{}, err
	}
	filter, err := reservations.NewExportFilter(query.Get("from"), query.Get("to"), id)
	return filter, reservationProblem(err)
}

type bookingCSV struct {
	response http.ResponseWriter
	writer   *csv.Writer
	written  int
}

func (b *bookingCSV) begin() error {
	b.response.Header().Set("Content-Type", "text/csv; charset=utf-8")
	b.response.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "bookings.csv"}))
	b.writer = csv.NewWriter(b.response)
	return b.writer.Write([]string{"booking id", "room", "slot start", "slot end", "email", "status", "created at", "cancelled at"})
}

func (b *bookingCSV) writeBooking(row reservations.ExportBooking) error {
	if b.writer == nil {
		if err := b.begin(); err != nil {
			return err
		}
	}
	cancelled := ""
	if row.CancelledAt != nil {
		cancelled = formatInstant(*row.CancelledAt)
	}
	record := []string{
		strconv.FormatInt(int64(row.ID), 10), safeSpreadsheetCell(row.RoomName), formatInstant(row.Start), formatInstant(row.End),
		safeSpreadsheetCell(string(row.Email)), string(row.Status), formatInstant(row.CreatedAt), cancelled,
	}
	if err := b.writer.Write(record); err != nil {
		return err
	}
	b.written++
	if b.written == 1 || b.written%csvFlushRows == 0 {
		return b.flush()
	}
	return nil
}

func (b *bookingCSV) finish() error {
	if b.writer == nil {
		if err := b.begin(); err != nil {
			return err
		}
	}
	return b.flush()
}

func (b *bookingCSV) flush() error {
	b.writer.Flush()
	if err := b.writer.Error(); err != nil {
		return err
	}
	return http.NewResponseController(b.response).Flush()
}

func safeSpreadsheetCell(value string) string {
	visible := strings.TrimLeftFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.In(r, unicode.Cf)
	})
	prefix, _ := utf8.DecodeRuneInString(visible)
	if strings.ContainsRune("=+-@＝＋－＠", prefix) {
		return "'" + value
	}
	return value
}
