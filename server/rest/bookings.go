package rest

import (
	"net/http"
	"strconv"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	bookingsPath                 = "/bookings"
	myBookingsPath               = "/me/bookings"
	bookingCancelPathPattern     = bookingsPath + "/{id}/cancel"
	bookingReschedulePathPattern = bookingsPath + "/{id}/reschedule"
	bookingIDParam               = "id"
	bookingIDBits                = 63
	bookingCancelSegment         = "cancel"
	bookingRescheduleSegment     = "reschedule"
)

type myBookingsResponse struct {
	Bookings []bookingResponse `json:"bookings"`
}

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

func toBookingResponses(bookings []scheduling.Booking, location *time.Location) []bookingResponse {
	responses := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		responses = append(responses, toBookingResponse(booking, location))
	}
	return responses
}

func handleMyBookings(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		bookings, err := service.MyBookings(r.Context(), caller)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, myBookingsResponse{Bookings: toBookingResponses(bookings, location)})
	}
}

func parseBookingID(raw string) (scheduling.BookingID, error) {
	id, err := strconv.ParseUint(raw, 10, bookingIDBits)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != raw {
		return 0, scheduling.ErrBookingNotFound
	}
	return scheduling.BookingID(id), nil
}

func handleCancel(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		id, err := parseBookingID(r.PathValue(bookingIDParam))
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		booking, err := service.Cancel(r.Context(), caller, id)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, toBookingResponse(booking, location))
	}
}

func handleReschedule(service *scheduling.Service, location *time.Location) callerHandler {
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
		id, err := parseBookingID(r.PathValue(bookingIDParam))
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		booking, err := service.Reschedule(r.Context(), caller, id, input)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, toBookingResponse(booking, location))
	}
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
