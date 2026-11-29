package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const bookingsPath = "/bookings"

type bookingRequest struct {
	RoomID    *int64  `json:"room_id"`
	SlotStart *string `json:"slot_start"`
}

type bookingResponse struct {
	ID          int64   `json:"id"`
	RoomID      int64   `json:"room_id"`
	RoomName    string  `json:"room_name"`
	SlotStart   string  `json:"slot_start"`
	SlotEnd     string  `json:"slot_end"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	CancelledAt *string `json:"cancelled_at"`
}

func toBookingInput(request bookingRequest) (scheduling.BookingInput, error) {
	if request.RoomID == nil || request.SlotStart == nil {
		return scheduling.BookingInput{}, NewAppError(InvalidRequest, "room_id and slot_start are required")
	}
	slotStart, err := time.Parse(time.RFC3339, *request.SlotStart)
	if err != nil {
		return scheduling.BookingInput{}, invalidFieldAppError([]FieldError{
			newFieldError("slot_start", "must be an RFC 3339 time"),
		})
	}
	return scheduling.BookingInput{RoomID: scheduling.RoomID(*request.RoomID), SlotStart: slotStart}, nil
}

func toBookingResponse(booking scheduling.Booking, location *time.Location) bookingResponse {
	response := bookingResponse{
		ID:        int64(booking.ID),
		RoomID:    int64(booking.RoomID),
		RoomName:  string(booking.RoomName),
		SlotStart: formatTimestamp(booking.Slot.Time(), location),
		SlotEnd:   formatTimestamp(booking.Slot.End(), location),
		Status:    string(booking.Status),
		CreatedAt: formatTimestamp(booking.CreatedAt, location),
	}
	if booking.Status == scheduling.BookingCancelled {
		cancelledAt := formatTimestamp(booking.CancelledAt, location)
		response.CancelledAt = &cancelledAt
	}
	return response
}

func handleBook(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		var request bookingRequest
		if err := decodeJSON(r, &request); err != nil {
			WriteProblem(w, r, err)
			return
		}
		input, err := toBookingInput(request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		booking, err := service.Book(r.Context(), caller, input)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, toBookingResponse(booking, location))
	}
}
