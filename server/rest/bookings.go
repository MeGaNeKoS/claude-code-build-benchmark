package rest

import (
	"net/http"
	"strconv"
	"time"

	schedulingservice "roombooking/services/scheduling"
)

type bookBody struct {
	RoomID    *int64  `json:"room_id"`
	SlotStart *string `json:"slot_start"`
}

type bookingResponse struct {
	ID          int64   `json:"id"`
	RoomID      int64   `json:"room_id"`
	SlotStart   string  `json:"slot_start"`
	SlotEnd     string  `json:"slot_end"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CancelledAt *string `json:"cancelled_at,omitempty"`
}

func cancelHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		booking, err := service.Cancel(r.Context(), callerFrom(r.Context()).ID, bookingIDFromPath(r))
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, bookingResponseFrom(booking, location))
	}
}

func rescheduleHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body bookBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := bookRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		booking, err := service.Reschedule(r.Context(), callerFrom(r.Context()).ID, bookingIDFromPath(r), request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, bookingResponseFrom(booking, location))
	}
}

func bookingIDFromPath(r *http.Request) schedulingservice.BookingID {
	value, err := strconv.ParseInt(r.PathValue("booking_id"), 10, 64)
	if err != nil || value < 1 {
		return 0
	}
	return schedulingservice.BookingID(value)
}

func bookHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body bookBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := bookRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		booking, err := service.Book(r.Context(), callerFrom(r.Context()).ID, request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, bookingResponseFrom(booking, location))
	}
}

func bookRequestFrom(body bookBody) (schedulingservice.BookRequest, error) {
	if body.RoomID == nil {
		return schedulingservice.BookRequest{}, missingFieldError("room_id")
	}
	if body.SlotStart == nil {
		return schedulingservice.BookRequest{}, missingFieldError("slot_start")
	}
	if *body.RoomID < 1 {
		return schedulingservice.BookRequest{}, schedulingservice.ErrRoomNotFound
	}
	slotStart, err := time.Parse(time.RFC3339, *body.SlotStart)
	if err != nil {
		return schedulingservice.BookRequest{}, NewAppError(ProblemCodeInvalidSlotStart,
			"The slot start must be an RFC 3339 time, such as 2027-03-28T09:00:00+01:00.")
	}
	return schedulingservice.BookRequest{
		RoomID:    schedulingservice.RoomID(*body.RoomID),
		SlotStart: slotStart,
	}, nil
}

func bookingResponseFrom(booking schedulingservice.Booking, location *time.Location) bookingResponse {
	response := bookingResponse{
		ID:        int64(booking.ID),
		RoomID:    int64(booking.RoomID),
		SlotStart: formatInstant(booking.SlotStart.Time(), location),
		SlotEnd:   formatInstant(booking.SlotStart.End(), location),
		Status:    string(booking.Status),
		CreatedAt: formatInstant(booking.CreatedAt, location),
	}
	if booking.Status == schedulingservice.BookingCancelled {
		cancelledAt := formatInstant(booking.CancelledAt, location)
		response.CancelledAt = &cancelledAt
	}
	return response
}

func formatInstant(instant time.Time, location *time.Location) string {
	return instant.In(location).Format(time.RFC3339)
}
