package rest

import (
	"net/http"
	"time"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

type slotResponse struct {
	Start      string    `json:"start"`
	End        string    `json:"end"`
	Capacity   int       `json:"capacity"`
	SeatsTaken int       `json:"seats_taken"`
	BookedBy   *[]string `json:"booked_by,omitempty"`
}

type dayViewResponse struct {
	RoomID int64          `json:"room_id"`
	Date   string         `json:"date"`
	Slots  []slotResponse `json:"slots"`
}

func dayViewHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID, err := roomIDFromPath(r)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		date, err := localDateFromQuery(r, dateQueryParameter)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		viewer := callerFrom(r.Context())
		view, err := service.DayView(r.Context(), viewer, roomID, date)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, dayViewResponseFrom(view, location, viewer.Role == accountsservice.RoleAdmin))
	}
}

const dateQueryParameter = "date"

func localDateFromQuery(r *http.Request, name string) (schedulingservice.LocalDate, error) {
	parsed, err := time.Parse(time.DateOnly, r.URL.Query().Get(name))
	if err != nil {
		return schedulingservice.LocalDate{}, NewAppError(ProblemCodeInvalidDate,
			"The date must be a calendar date written as YYYY-MM-DD.")
	}
	return schedulingservice.LocalDate{Year: parsed.Year(), Month: parsed.Month(), Day: parsed.Day()}, nil
}

func dayViewResponseFrom(view schedulingservice.DayView, location *time.Location, viewerIsAdmin bool) dayViewResponse {
	slots := make([]slotResponse, 0, len(view.Slots))
	for _, slot := range view.Slots {
		response := slotResponse{
			Start:      formatInstant(slot.Start.Time(), location),
			End:        formatInstant(slot.Start.End(), location),
			Capacity:   int(slot.Capacity),
			SeatsTaken: slot.Seats,
		}
		if viewerIsAdmin {
			bookers := emailStrings(slot.BookedBy)
			response.BookedBy = &bookers
		}
		slots = append(slots, response)
	}
	return dayViewResponse{
		RoomID: int64(view.RoomID),
		Date:   formatLocalDate(view.Date),
		Slots:  slots,
	}
}

func emailStrings(emails []accountsservice.Email) []string {
	values := make([]string, 0, len(emails))
	for _, email := range emails {
		values = append(values, string(email))
	}
	return values
}

func formatLocalDate(date schedulingservice.LocalDate) string {
	return time.Date(date.Year, date.Month, date.Day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}
