package rest

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	schedulingservice "roombooking/services/scheduling"
)

const (
	exportFlushRows      = 500
	exportContentType    = "text/csv; charset=utf-8"
	fromQueryParameter   = "from"
	toQueryParameter     = "to"
	roomIDQueryParameter = "room_id"
	formulaTriggers      = "=+-@\t\r"
	formulaGuardPrefix   = "'"
)

var exportHeader = []string{"booking_id", "room", "slot_start", "slot_end", "email", "status", "created_at", "cancelled_at"}

type sentBytesTracker struct {
	http.ResponseWriter
	sentBytes bool
}

func (t *sentBytesTracker) Write(body []byte) (int, error) {
	written, err := t.ResponseWriter.Write(body)
	if written > 0 {
		t.sentBytes = true
	}
	return written, err
}

func exportBookingsHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		request, err := exportRequestFrom(r)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		rows, err := service.ExportBookings(r.Context(), request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		tracker := &sentBytesTracker{ResponseWriter: w}
		if err := writeExportCSV(tracker, rows, location); err != nil {
			if !tracker.sentBytes {
				WriteProblem(w, r, err)
				return
			}
			loggerFrom(r.Context()).Error("export write failed after the response started",
				"request_id", requestIDFrom(r.Context()),
				"error", err.Error(),
			)
		}
	}
}

func exportRequestFrom(r *http.Request) (schedulingservice.ExportRequest, error) {
	from, err := localDateFromQuery(r, fromQueryParameter)
	if err != nil {
		return schedulingservice.ExportRequest{}, err
	}
	to, err := localDateFromQuery(r, toQueryParameter)
	if err != nil {
		return schedulingservice.ExportRequest{}, err
	}
	request := schedulingservice.ExportRequest{From: from, To: to}
	query := r.URL.Query()
	if query.Has(roomIDQueryParameter) {
		roomID, err := parseRoomID(query.Get(roomIDQueryParameter))
		if err != nil {
			return schedulingservice.ExportRequest{}, err
		}
		request.RoomID = &roomID
	}
	return request, nil
}

func writeExportCSV(w http.ResponseWriter, rows []schedulingservice.ExportRow, location *time.Location) error {
	w.Header().Set("Content-Type", exportContentType)
	csvWriter := csv.NewWriter(w)
	if err := csvWriter.Write(exportHeader); err != nil {
		return err
	}
	for index, row := range rows {
		if err := csvWriter.Write(exportRecord(row, location)); err != nil {
			return err
		}
		if (index+1)%exportFlushRows == 0 {
			csvWriter.Flush()
			if err := csvWriter.Error(); err != nil {
				return err
			}
		}
	}
	csvWriter.Flush()
	return csvWriter.Error()
}

func exportRecord(row schedulingservice.ExportRow, location *time.Location) []string {
	booking := row.Booking
	cancelledAt := ""
	if booking.Status == schedulingservice.BookingCancelled {
		cancelledAt = formatInstant(booking.CancelledAt, location)
	}
	cells := []string{
		strconv.FormatInt(int64(booking.ID), 10),
		string(row.RoomName),
		formatInstant(booking.SlotStart.Time(), location),
		formatInstant(booking.SlotStart.End(), location),
		string(row.Email),
		string(booking.Status),
		formatInstant(booking.CreatedAt, location),
		cancelledAt,
	}
	for i, cell := range cells {
		cells[i] = neutralizeFormula(cell)
	}
	return cells
}

func neutralizeFormula(cell string) string {
	if cell == "" || !strings.ContainsAny(cell[:1], formulaTriggers) {
		return cell
	}
	return formulaGuardPrefix + cell
}
