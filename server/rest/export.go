package rest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"roombooking/services/booking"
)

const (
	exportRoomParam         = "room_id"
	exportContentType       = "text/csv; charset=utf-8"
	exportDispositionFormat = `attachment; filename="bookings_%s_%s.csv"`
	formulaLeaders          = "=+-@\t\r"
	formulaGuardPrefix      = "'"
	exportStoppedMessage    = "export stream stopped"
	exportFailedMessage     = "export stream failed"
)

var exportHeader = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

func registerExportRoutes(mux *http.ServeMux, deps Dependencies) {
	admin := func(h http.Handler) http.Handler {
		return requireCaller(deps.Accounts, requireAdmin(h))
	}
	mux.Handle("GET /v1/admin/bookings/export", admin(exportBookings(deps)))
}

func exportBookings(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		query, err := exportQuery(r.URL.Query())
		if err != nil {
			return err
		}
		rows, err := deps.Booking.ExportBookings(r.Context(), query)
		if err != nil {
			return err
		}
		return streamExport(w, r, deps, query, rows)
	}
}

func exportQuery(values url.Values) (booking.ExportQuery, error) {
	from, to, err := rangeParams(values)
	if err != nil {
		return booking.ExportQuery{}, err
	}
	return booking.ExportQuery{From: from, To: to, Room: exportRoomFilter(values)}, nil
}

func exportRoomFilter(values url.Values) *booking.RoomID {
	id := values.Get(exportRoomParam)
	if id == "" {
		return nil
	}
	room := booking.RoomID(id)
	return &room
}

func streamExport(w http.ResponseWriter, r *http.Request, deps Dependencies, query booking.ExportQuery, rows iter.Seq2[booking.ExportRow, error]) error {
	next, stop := iter.Pull2(rows)
	defer stop()
	row, more, err := nextExportRow(next)
	if err != nil {
		return err
	}
	setExportHeaders(w.Header(), query)
	stream := newExportStream(w, r, deps)
	if err := stream.writeHeader(); err != nil {
		return stream.stop(err)
	}
	for more {
		if err := stream.writeRow(row); err != nil {
			return stream.stop(err)
		}
		row, more, err = nextExportRow(next)
		if err != nil {
			return stream.endOnSequenceError(err)
		}
	}
	if err := stream.flush(); err != nil {
		return stream.stop(err)
	}
	return nil
}

func nextExportRow(next func() (booking.ExportRow, error, bool)) (booking.ExportRow, bool, error) {
	row, failure, more := next()
	return row, more, failure
}

func setExportHeaders(header http.Header, query booking.ExportQuery) {
	header.Set("Content-Type", exportContentType)
	header.Set("Content-Disposition", fmt.Sprintf(exportDispositionFormat, query.From.String(), query.To.String()))
}

type exportStream struct {
	request    *http.Request
	logger     *slog.Logger
	writer     *csv.Writer
	controller *http.ResponseController
	location   *time.Location
}

func newExportStream(w http.ResponseWriter, r *http.Request, deps Dependencies) exportStream {
	return exportStream{
		request:    r,
		logger:     deps.Logger,
		writer:     csv.NewWriter(w),
		controller: http.NewResponseController(w),
		location:   deps.Location,
	}
}

func (s exportStream) writeHeader() error {
	if err := s.writer.Write(exportHeader); err != nil {
		return err
	}
	return s.flush()
}

func (s exportStream) writeRow(row booking.ExportRow) error {
	return s.writer.Write(exportCells(row, s.location))
}

func (s exportStream) flush() error {
	s.writer.Flush()
	if err := s.writer.Error(); err != nil {
		return err
	}
	return s.controller.Flush()
}

func (s exportStream) stop(cause error) error {
	s.logger.Warn(exportStoppedMessage, "request_id", requestIDFrom(s.request.Context()), "error", cause)
	return nil
}

func (s exportStream) endOnSequenceError(cause error) error {
	if s.request.Context().Err() != nil {
		return s.stop(cause)
	}
	if flushErr := s.flush(); flushErr != nil {
		cause = errors.Join(cause, flushErr)
	}
	s.logger.Error(exportFailedMessage, "request_id", requestIDFrom(s.request.Context()), "error", cause)
	panic(http.ErrAbortHandler)
}

func exportCells(row booking.ExportRow, location *time.Location) []string {
	cells := []string{
		string(row.Booking.ID),
		row.RoomName,
		formatInstant(row.Booking.Start, location),
		formatInstant(row.Booking.End(), location),
		string(row.Email),
		string(row.Booking.State),
		formatInstant(row.Booking.CreatedAt, location),
		cancelledCell(row.Booking, location),
	}
	for index, cell := range cells {
		cells[index] = guardCell(cell)
	}
	return cells
}

func cancelledCell(current booking.Booking, location *time.Location) string {
	if current.State != booking.StateCancelled {
		return ""
	}
	return formatInstant(current.CancelledAt, location)
}

func guardCell(value string) string {
	if value == "" || !strings.ContainsRune(formulaLeaders, rune(value[0])) {
		return value
	}
	return formulaGuardPrefix + value
}
