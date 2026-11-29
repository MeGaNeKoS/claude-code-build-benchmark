package rest

import (
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

type waitlistEntryResponse struct {
	RoomID   int64  `json:"room_id"`
	Start    string `json:"start"`
	End      string `json:"end"`
	JoinedAt string `json:"joined_at"`
}

type ownWaitlistEntryResponse struct {
	waitlistEntryResponse
	RoomName string `json:"room_name"`
}

type ownWaitlistResponse struct {
	Entries []ownWaitlistEntryResponse `json:"entries"`
}

type waitlistHandler struct {
	service  *booking.Service
	logger   *slog.Logger
	location *time.Location
}

func (h waitlistHandler) join(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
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
	entry, err := h.service.JoinWaitlist(r.Context(), caller, booking.RoomID(request.RoomID), start)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusCreated, toWaitlistEntryResponse(entry, h.location))
}

func (h waitlistHandler) listOwn(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	own, err := h.service.OwnWaitlist(r.Context(), caller)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	responses := make([]ownWaitlistEntryResponse, 0, len(own))
	for _, entry := range own {
		responses = append(responses, toOwnWaitlistEntryResponse(entry, h.location))
	}
	h.writeBody(w, r, http.StatusOK, ownWaitlistResponse{Entries: responses})
}

func (h waitlistHandler) writeBody(w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := writeJSON(w, status, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}

func toWaitlistEntryResponse(entry booking.WaitlistEntry, location *time.Location) waitlistEntryResponse {
	return waitlistEntryResponse{
		RoomID:   int64(entry.RoomID),
		Start:    formatInstant(entry.Slot.Start(), location),
		End:      formatInstant(entry.Slot.End(), location),
		JoinedAt: formatInstant(entry.JoinedAt, location),
	}
}

func toOwnWaitlistEntryResponse(own booking.OwnWaitlistEntry, location *time.Location) ownWaitlistEntryResponse {
	return ownWaitlistEntryResponse{
		waitlistEntryResponse: toWaitlistEntryResponse(own.Entry, location),
		RoomName:              own.RoomName,
	}
}
