package rest

import (
	"encoding/csv"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"room-booking/services/accounts"
	"room-booking/services/booking"
)

func (api roomAPI) export(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	filter, err := exportFilter(r.URL.RawQuery)
	if err != nil {
		return err
	}
	stream := csvStream{output: w}
	if err = api.service.Export(r.Context(), filter, stream.write); err != nil {
		return bookingFailure(err)
	}
	if err := stream.begin(); err != nil {
		return err
	}
	stream.writer.Flush()
	return stream.writer.Error()
}

func exportFilter(raw string) (booking.ExportFilter, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return booking.ExportFilter{}, refusal(400, "invalid_filter", "Invalid export filters.")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "from" && key != "to" && key != "room_id") {
			return booking.ExportFilter{}, refusal(400, "invalid_filter", "Use from, to and optional room_id once each.")
		}
	}
	filter := booking.ExportFilter{From: q.Get("from"), To: q.Get("to")}
	if q.Has("room_id") {
		filter.RoomID, err = strconv.ParseInt(q.Get("room_id"), 10, 64)
		if err != nil || filter.RoomID < 1 {
			return filter, invalid("room_id", "invalid_room", "Provide a positive room ID.")
		}
	}
	return filter, nil
}

type csvStream struct {
	output http.ResponseWriter
	writer *csv.Writer
}

func (s *csvStream) begin() error {
	if s.writer != nil {
		return nil
	}
	s.output.Header().Set("Content-Type", "text/csv; charset=utf-8")
	s.output.Header().Set("Content-Disposition", `attachment; filename="bookings.csv"`)
	s.output.WriteHeader(200)
	s.writer = csv.NewWriter(s.output)
	s.writer.UseCRLF = true
	return s.writer.Write([]string{"booking id", "room", "slot start", "slot end", "email", "status", "created at", "cancelled at"})
}

func (s *csvStream) write(row booking.ExportRow) error {
	if err := s.begin(); err != nil {
		return err
	}
	cancelled := ""
	if row.CancelledAt != nil {
		cancelled = row.CancelledAt.Format(time.RFC3339Nano)
	}
	return s.writer.Write([]string{
		strconv.FormatInt(row.ID, 10), safeCell(row.RoomName), row.Start.Format(time.RFC3339), row.End().Format(time.RFC3339),
		safeCell(row.Email), string(row.Status), row.Created.Format(time.RFC3339Nano), cancelled,
	})
}

func safeCell(value string) string {
	first, _ := utf8.DecodeRuneInString(strings.TrimLeftFunc(value, func(r rune) bool { return unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }))
	if strings.ContainsRune("=+-@＝＋－＠", first) {
		return "\t" + value
	}
	return value
}
