package rest

import (
	"net/http"
	"time"

	"roombooking/services/booking"
)

type entryResponse struct {
	ID       booking.EntryID    `json:"id"`
	RoomID   booking.RoomID     `json:"room_id"`
	Start    string             `json:"start"`
	End      string             `json:"end"`
	State    booking.EntryState `json:"state"`
	JoinedAt string             `json:"joined_at"`
	EndedAt  *string            `json:"ended_at"`
}

type myEntryResponse struct {
	entryResponse
	RoomName string `json:"room_name"`
}

type myEntriesResponse struct {
	Entries []myEntryResponse `json:"entries"`
}

func registerWaitlistRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	mux.Handle("POST /v1/waitlist-entries", signedIn(joinWaitlist(deps)))
	mux.Handle("POST /v1/waitlist-entries/{id}/withdraw", signedIn(withdrawEntry(deps)))
	mux.Handle("GET /v1/me/waitlist-entries", signedIn(myWaitlistEntries(deps)))
}

func joinWaitlist(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		var body bookingRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		roomID, start, err := bookingTarget(body)
		if err != nil {
			return err
		}
		joined, err := deps.Booking.JoinWaitlist(r.Context(), caller, roomID, start)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toEntryResponse(joined, deps.Location))
	}
}

func withdrawEntry(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		withdrawn, err := deps.Booking.WithdrawEntry(r.Context(), caller, booking.EntryID(r.PathValue("id")))
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toEntryResponse(withdrawn, deps.Location))
	}
}

func myWaitlistEntries(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		from, to, err := rangeParams(r.URL.Query())
		if err != nil {
			return err
		}
		listings, err := deps.Booking.MyWaitlistEntries(r.Context(), caller, from, to)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toMyEntriesResponse(listings, deps.Location))
	}
}

func toEntryResponse(entry booking.WaitingEntry, location *time.Location) entryResponse {
	return entryResponse{
		ID:       entry.ID,
		RoomID:   entry.RoomID,
		Start:    formatInstant(entry.Start, location),
		End:      formatInstant(entry.End(), location),
		State:    entry.State,
		JoinedAt: formatInstant(entry.JoinedAt, location),
		EndedAt:  optionalInstant(entry.EndedAt, location),
	}
}

func toMyEntriesResponse(listings []booking.EntryListing, location *time.Location) myEntriesResponse {
	responses := make([]myEntryResponse, 0, len(listings))
	for _, listing := range listings {
		responses = append(responses, toMyEntryResponse(listing, location))
	}
	return myEntriesResponse{Entries: responses}
}

func toMyEntryResponse(listing booking.EntryListing, location *time.Location) myEntryResponse {
	return myEntryResponse{
		entryResponse: toEntryResponse(listing.Entry, location),
		RoomName:      listing.RoomName,
	}
}
