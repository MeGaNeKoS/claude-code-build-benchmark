package rest

import (
	"encoding/csv"
	"mime"
	"net/http"
	"strconv"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	exportFromParam   = "from"
	exportToParam     = "to"
	exportRoomParam   = "room_id"
	exportContentType = "text/csv"
	exportCharset     = "utf-8"
	exportFileExt     = ".csv"
)

var exportHeaderRow = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

type exportQuery struct {
	request booking.ExportRequest
	from    string
	to      string
}

type csvExport struct {
	response http.ResponseWriter
	records  *csv.Writer
	location *time.Location
	fileName string
	started  bool
}

func (h bookingsHandler) exportBookings(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	query, err := parseExportQuery(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	export := &csvExport{
		response: w,
		records:  csv.NewWriter(w),
		location: h.location,
		fileName: exportFileName(query.from, query.to),
	}
	query.request.Emit = export.writeRow
	err = h.service.ExportBookings(r.Context(), caller, query.request)
	switch {
	case err == nil:
		if finishErr := export.finish(); finishErr != nil {
			h.abortExport(r, finishErr)
		}
	case !export.started:
		writeProblem(w, r, h.logger, err)
	default:
		h.abortExport(r, err)
	}
}

func (h bookingsHandler) abortExport(r *http.Request, cause error) {
	h.logger.ErrorContext(r.Context(), "bookings export cut after the header was written", "request_id", requestIDFrom(r.Context()), "error", cause)
	panic(http.ErrAbortHandler)
}

func parseExportQuery(r *http.Request) (exportQuery, error) {
	values := r.URL.Query()
	filter, err := parseExportFilter(values.Get(exportFromParam), values.Get(exportToParam), values.Get(exportRoomParam))
	if err != nil {
		return exportQuery{}, err
	}
	return exportQuery{
		request: booking.ExportRequest{Filter: filter},
		from:    values.Get(exportFromParam),
		to:      values.Get(exportToParam),
	}, nil
}

func parseExportFilter(rawFrom, rawTo, rawRoom string) (booking.ExportFilter, error) {
	from, err := parseDayDate(rawFrom, exportFromParam)
	if err != nil {
		return booking.ExportFilter{}, err
	}
	to, err := parseDayDate(rawTo, exportToParam)
	if err != nil {
		return booking.ExportFilter{}, err
	}
	roomID, err := parseOptionalRoomID(rawRoom)
	if err != nil {
		return booking.ExportFilter{}, err
	}
	return booking.ExportFilter{From: from, To: to, RoomID: roomID}, nil
}

func parseOptionalRoomID(raw string) (booking.RoomID, error) {
	if raw == "" {
		return 0, nil
	}
	return parseRoomIDValue(raw)
}

func exportFileName(from, to string) string {
	return "bookings-" + from + "-" + to + exportFileExt
}

func (e *csvExport) writeRow(row booking.ExportRow) error {
	if err := e.start(); err != nil {
		return err
	}
	return e.writeRecord(exportCells(row, e.location))
}

func (e *csvExport) finish() error {
	return e.start()
}

func (e *csvExport) start() error {
	if e.started {
		return nil
	}
	e.started = true
	e.response.Header().Set("Content-Type", mime.FormatMediaType(exportContentType, map[string]string{"charset": exportCharset}))
	e.response.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": e.fileName}))
	e.response.WriteHeader(http.StatusOK)
	return e.writeRecord(exportHeaderRow)
}

func (e *csvExport) writeRecord(record []string) error {
	if err := e.records.Write(record); err != nil {
		return err
	}
	e.records.Flush()
	return e.records.Error()
}

func exportCells(row booking.ExportRow, location *time.Location) []string {
	cells := []string{
		strconv.FormatInt(int64(row.BookingID), 10),
		row.RoomName,
		formatInstant(row.Slot.Start(), location),
		formatInstant(row.Slot.End(), location),
		string(row.Email),
		string(row.Status),
		formatInstant(row.CreatedAt, location),
		optionalInstant(row.CancelledAt, location),
	}
	for index, cell := range cells {
		cells[index] = neutralizeFormula(cell)
	}
	return cells
}

func optionalInstant(instant time.Time, location *time.Location) string {
	if instant.IsZero() {
		return ""
	}
	return formatInstant(instant, location)
}
