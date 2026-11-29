package rest

import (
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	bookingRoomIDKey        = "room_id"
	bookingStartKey         = "start"
	roomIDNotPositiveDetail = "must be the id of a room"
	startNotRFC3339Detail   = "must be an RFC 3339 instant"
)

type bookingRequest struct {
	RoomID int64  `json:"room_id"`
	Start  string `json:"start"`
}

type bookingResponse struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type ownBookingResponse struct {
	bookingResponse
	RoomName string `json:"room_name"`
}

type ownBookingsResponse struct {
	Bookings []ownBookingResponse `json:"bookings"`
}

type bookingsHandler struct {
	service  *booking.Service
	logger   *slog.Logger
	location *time.Location
}

func (h bookingsHandler) create(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	var request bookingRequest
	if err := decodeJSON(r, &request); err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	start, err := checkBookingRequest(request)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	booked, err := h.service.Book(r.Context(), caller, booking.RoomID(request.RoomID), start)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusCreated, toBookingResponse(booked, h.location))
}

func (h bookingsHandler) listOwn(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	own, err := h.service.OwnUpcomingBookings(r.Context(), caller)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	responses := make([]ownBookingResponse, 0, len(own))
	for _, entry := range own {
		responses = append(responses, toOwnBookingResponse(entry, h.location))
	}
	h.writeBody(w, r, http.StatusOK, ownBookingsResponse{Bookings: responses})
}

func (h bookingsHandler) writeBody(w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := writeJSON(w, status, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}

func checkBookingRequest(request bookingRequest) (time.Time, error) {
	var fields []booking.FieldError
	if request.RoomID <= 0 {
		fields = append(fields, booking.FieldError{Field: bookingRoomIDKey, Reason: roomIDNotPositiveDetail})
	}
	start, err := time.Parse(time.RFC3339, request.Start)
	if err != nil {
		fields = append(fields, booking.FieldError{Field: bookingStartKey, Reason: startNotRFC3339Detail})
	}
	if len(fields) > 0 {
		return time.Time{}, &booking.ValidationError{Fields: fields}
	}
	return start, nil
}

func toBookingResponse(booked booking.Booking, location *time.Location) bookingResponse {
	return bookingResponse{
		ID:        int64(booked.ID),
		RoomID:    int64(booked.RoomID),
		Start:     formatInstant(booked.Slot.Start(), location),
		End:       formatInstant(booked.Slot.End(), location),
		Status:    string(booked.Status),
		CreatedAt: formatInstant(booked.CreatedAt, location),
	}
}

func toOwnBookingResponse(own booking.OwnBooking, location *time.Location) ownBookingResponse {
	return ownBookingResponse{
		bookingResponse: toBookingResponse(own.Booking, location),
		RoomName:        own.RoomName,
	}
}
