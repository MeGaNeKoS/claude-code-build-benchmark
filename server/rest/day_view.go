package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	dayDatePathValue      = "date"
	dateLayout            = "2006-01-02"
	dateField             = "date"
	dateNotCalendarDetail = "must be a calendar date as YYYY-MM-DD"
)

type dayViewResponse struct {
	RoomID int64             `json:"room_id"`
	Date   string            `json:"date"`
	Slots  []daySlotResponse `json:"slots"`
}

type daySlotResponse struct {
	Start    string    `json:"start"`
	End      string    `json:"end"`
	Capacity int       `json:"capacity"`
	Taken    int       `json:"taken"`
	BookedBy *[]string `json:"booked_by,omitempty"`
}

func (h bookingsHandler) dayView(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	roomID, err := parseRoomID(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	date, err := parseDayDate(r.PathValue(dayDatePathValue), dateField)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	view, err := h.service.DayView(r.Context(), caller, roomID, date)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusOK, toDayViewResponse(view, h.location))
}

func parseDayDate(raw, field string) (booking.LocalDate, error) {
	parsed, err := time.Parse(dateLayout, raw)
	if err != nil || parsed.Format(dateLayout) != raw {
		return booking.LocalDate{}, &booking.ValidationError{Fields: []booking.FieldError{{Field: field, Reason: dateNotCalendarDetail}}}
	}
	return booking.LocalDate{Year: parsed.Year(), Month: parsed.Month(), Day: parsed.Day()}, nil
}

func toDayViewResponse(view booking.DayView, location *time.Location) dayViewResponse {
	slots := make([]daySlotResponse, 0, len(view.Slots))
	for _, slot := range view.Slots {
		slots = append(slots, toDaySlotResponse(slot, location))
	}
	return dayViewResponse{
		RoomID: int64(view.RoomID),
		Date:   time.Date(view.Date.Year, view.Date.Month, view.Date.Day, 0, 0, 0, 0, time.UTC).Format(dateLayout),
		Slots:  slots,
	}
}

func toDaySlotResponse(slot booking.DaySlot, location *time.Location) daySlotResponse {
	response := daySlotResponse{
		Start:    formatInstant(slot.Slot.Start(), location),
		End:      formatInstant(slot.Slot.End(), location),
		Capacity: slot.Capacity,
		Taken:    slot.Taken,
	}
	if slot.BookedBy != nil {
		response.BookedBy = &slot.BookedBy
	}
	return response
}
