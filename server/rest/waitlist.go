package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	waitlistPath   = "/waitlist"
	myWaitlistPath = "/me/waitlist"
)

type waitlistEntryResponse struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	RoomName  string `json:"room_name"`
	SlotStart string `json:"slot_start"`
	SlotEnd   string `json:"slot_end"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type myWaitlistResponse struct {
	Entries []waitlistEntryResponse `json:"entries"`
}

func toWaitlistEntryResponse(entry scheduling.WaitlistEntry, location *time.Location) waitlistEntryResponse {
	return waitlistEntryResponse{
		ID:        int64(entry.ID),
		RoomID:    int64(entry.RoomID),
		RoomName:  string(entry.RoomName),
		SlotStart: formatTimestamp(entry.Slot.Time(), location),
		SlotEnd:   formatTimestamp(entry.Slot.End(), location),
		Status:    string(entry.Status),
		CreatedAt: formatTimestamp(entry.CreatedAt, location),
	}
}

func toWaitlistEntryResponses(entries []scheduling.WaitlistEntry, location *time.Location) []waitlistEntryResponse {
	responses := make([]waitlistEntryResponse, 0, len(entries))
	for _, entry := range entries {
		responses = append(responses, toWaitlistEntryResponse(entry, location))
	}
	return responses
}

func handleJoinWaitlist(service *scheduling.Service, location *time.Location) callerHandler {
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
		entry, err := service.JoinWaitlist(r.Context(), caller, input)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, toWaitlistEntryResponse(entry, location))
	}
}

func handleMyWaitlist(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		entries, err := service.MyWaitlist(r.Context(), caller)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, myWaitlistResponse{Entries: toWaitlistEntryResponses(entries, location)})
	}
}
