package rest

import (
	"net/http"
	"time"

	schedulingservice "roombooking/services/scheduling"
)

type waitlistEntryResponse struct {
	ID        int64  `json:"id"`
	RoomID    int64  `json:"room_id"`
	RoomName  string `json:"room_name,omitempty"`
	SlotStart string `json:"slot_start"`
	SlotEnd   string `json:"slot_end"`
	Status    string `json:"status"`
	JoinedAt  string `json:"joined_at"`
}

type waitlistEntriesResponse struct {
	Entries []waitlistEntryResponse `json:"entries"`
}

func joinWaitlistHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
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
		entry, err := service.JoinWaitlist(r.Context(), callerFrom(r.Context()).ID, request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, waitlistEntryResponseFrom(entry, location))
	}
}

func myWaitlistEntriesHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		listed, err := service.MyWaitlistEntries(r.Context(), callerFrom(r.Context()).ID)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, waitlistEntriesResponseFrom(listed, location))
	}
}

func waitlistEntryResponseFrom(entry schedulingservice.WaitlistEntry, location *time.Location) waitlistEntryResponse {
	return waitlistEntryResponse{
		ID:        int64(entry.ID),
		RoomID:    int64(entry.RoomID),
		SlotStart: formatInstant(entry.SlotStart.Time(), location),
		SlotEnd:   formatInstant(entry.SlotStart.End(), location),
		Status:    string(entry.Status),
		JoinedAt:  formatInstant(entry.JoinedAt, location),
	}
}

func waitlistEntriesResponseFrom(listed []schedulingservice.WaitlistEntryWithRoom, location *time.Location) waitlistEntriesResponse {
	entries := make([]waitlistEntryResponse, 0, len(listed))
	for _, item := range listed {
		response := waitlistEntryResponseFrom(item.Entry, location)
		response.RoomName = string(item.RoomName)
		entries = append(entries, response)
	}
	return waitlistEntriesResponse{Entries: entries}
}
