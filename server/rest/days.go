package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	roomDayPathPattern = roomPathPattern + "/days/{date}"
	dayParam           = "date"
	dateLayout         = "2006-01-02"
)

type dayViewResponse struct {
	RoomID int64             `json:"room_id"`
	Date   string            `json:"date"`
	Slots  []daySlotResponse `json:"slots"`
}

type daySlotResponse struct {
	Start      string    `json:"start"`
	End        string    `json:"end"`
	Capacity   int       `json:"capacity"`
	SeatsTaken int       `json:"seats_taken"`
	Bookers    *[]string `json:"bookers,omitempty"`
}

func parseDate(raw, field string) (scheduling.Date, error) {
	day, err := time.Parse(dateLayout, raw)
	if err != nil {
		return scheduling.Date{}, invalidFieldAppError([]FieldError{
			newFieldError(field, "must be a YYYY-MM-DD calendar date"),
		})
	}
	return scheduling.Date{Year: day.Year(), Month: day.Month(), Day: day.Day()}, nil
}

func formatDate(date scheduling.Date) string {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC).Format(dateLayout)
}

func toDayViewResponse(view scheduling.DayView, location *time.Location) dayViewResponse {
	slots := make([]daySlotResponse, 0, len(view.Slots))
	for _, slot := range view.Slots {
		slots = append(slots, toDaySlotResponse(slot, location))
	}
	return dayViewResponse{
		RoomID: int64(view.RoomID),
		Date:   formatDate(view.Date),
		Slots:  slots,
	}
}

func toDaySlotResponse(slot scheduling.DaySlot, location *time.Location) daySlotResponse {
	response := daySlotResponse{
		Start:      formatTimestamp(slot.Slot.Time(), location),
		End:        formatTimestamp(slot.Slot.End(), location),
		Capacity:   int(slot.Capacity),
		SeatsTaken: slot.SeatsTaken,
	}
	if slot.Bookers != nil {
		bookers := toBookerEmails(slot.Bookers)
		response.Bookers = &bookers
	}
	return response
}

func toBookerEmails(emails []accounts.Email) []string {
	bookers := make([]string, 0, len(emails))
	for _, email := range emails {
		bookers = append(bookers, string(email))
	}
	return bookers
}

func handleDayView(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		roomID, err := parseRoomID(r.PathValue(roomIDParam))
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		date, err := parseDate(r.PathValue(dayParam), dayParam)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		view, err := service.DayView(r.Context(), caller, roomID, date)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, toDayViewResponse(view, location))
	}
}
