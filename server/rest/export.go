package rest

import (
	"encoding/csv"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	exportBookingsPath    = "/admin/exports/bookings.csv"
	exportFromParam       = "from"
	exportToParam         = "to"
	exportRoomIDParam     = "room_id"
	exportContentType     = "text/csv; charset=utf-8"
	exportDispositionType = "attachment"
	formulaTriggers       = "=+-@\t\r"
	formulaGuardPrefix    = "'"
	unusedRoomID          = scheduling.RoomID(0)
)

var exportHeaderRow = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

func handleExportBookings(service *scheduling.Service, location *time.Location, logger *slog.Logger) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		filter, err := parseExportFilter(r.URL.Query())
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		export, err := newCSVExport(w, filter, location)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		err = service.ExportBookings(r.Context(), caller, filter, export.writeRow)
		if err == nil {
			err = export.finish()
		}
		if err == nil {
			return
		}
		if !export.started {
			WriteProblem(w, r, err)
			return
		}
		logger.Error("csv export stopped after the response started", "request_id", requestIDFrom(r.Context()), "error", err)
		panic(http.ErrAbortHandler)
	}
}

func parseExportFilter(query url.Values) (scheduling.ExportFilter, error) {
	from, err := parseDate(query.Get(exportFromParam), exportFromParam)
	if err != nil {
		return scheduling.ExportFilter{}, err
	}
	to, err := parseDate(query.Get(exportToParam), exportToParam)
	if err != nil {
		return scheduling.ExportFilter{}, err
	}
	filter := scheduling.ExportFilter{From: from, To: to}
	if query.Has(exportRoomIDParam) {
		room, roomErr := parseExportRoomID(query.Get(exportRoomIDParam))
		if roomErr != nil {
			return scheduling.ExportFilter{}, roomErr
		}
		filter.Room = &room
	}
	return filter, nil
}

func parseExportRoomID(raw string) (scheduling.RoomID, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if errors.Is(err, strconv.ErrSyntax) {
		return unusedRoomID, invalidFieldAppError([]FieldError{
			newFieldError(exportRoomIDParam, "must be an integer"),
		})
	}
	if err != nil || value < 1 {
		return unusedRoomID, nil
	}
	return scheduling.RoomID(value), nil
}

func neutralizeFormula(cell string) string {
	if cell != "" && strings.IndexByte(formulaTriggers, cell[0]) >= 0 {
		return formulaGuardPrefix + cell
	}
	return cell
}

func exportRecord(row scheduling.ExportRow, location *time.Location) []string {
	cells := []string{
		strconv.FormatInt(int64(row.BookingID), 10),
		string(row.RoomName),
		formatTimestamp(row.Slot.Time(), location),
		formatTimestamp(row.Slot.End(), location),
		string(row.Email),
		string(row.Status),
		formatTimestamp(row.CreatedAt, location),
		formatOptionalTimestamp(row.CancelledAt, location),
	}
	for i, cell := range cells {
		cells[i] = neutralizeFormula(cell)
	}
	return cells
}

func formatOptionalTimestamp(at time.Time, location *time.Location) string {
	if at.IsZero() {
		return ""
	}
	return formatTimestamp(at, location)
}

func exportFilename(filter scheduling.ExportFilter) string {
	return "bookings-" + formatDate(filter.From) + "-" + formatDate(filter.To) + ".csv"
}

type csvExport struct {
	response    http.ResponseWriter
	location    *time.Location
	disposition string
	writer      *csv.Writer
	started     bool
}

func newCSVExport(response http.ResponseWriter, filter scheduling.ExportFilter, location *time.Location) (*csvExport, error) {
	disposition := mime.FormatMediaType(exportDispositionType, map[string]string{"filename": exportFilename(filter)})
	if disposition == "" {
		return nil, errors.New("export filename is not a valid media parameter")
	}
	return &csvExport{
		response:    response,
		location:    location,
		disposition: disposition,
		writer:      csv.NewWriter(response),
	}, nil
}

func (e *csvExport) writeRow(row scheduling.ExportRow) error {
	if err := e.start(); err != nil {
		return err
	}
	return e.writeRecord(exportRecord(row, e.location))
}

func (e *csvExport) finish() error {
	return e.start()
}

func (e *csvExport) start() error {
	if e.started {
		return nil
	}
	e.started = true
	e.response.Header().Set("Content-Type", exportContentType)
	e.response.Header().Set("Content-Disposition", e.disposition)
	e.response.WriteHeader(http.StatusOK)
	return e.writeRecord(exportHeaderRow)
}

func (e *csvExport) writeRecord(record []string) error {
	if err := e.writer.Write(record); err != nil {
		return err
	}
	e.writer.Flush()
	return e.writer.Error()
}
