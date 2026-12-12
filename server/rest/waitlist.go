package rest

import (
	"net/http"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

type waitEntryBody struct {
	ID     reservations.WaitlistID `json:"id"`
	RoomID reservations.RoomID     `json:"room_id"`
	Start  string                  `json:"start"`
}

func (s *Server) registerWaitlist() {
	s.register("/v1/waitlist", map[string]endpoint{
		http.MethodGet: s.signedIn(s.ownWaitlist), http.MethodPost: s.signedIn(s.joinWaitlist),
	})
	s.register("/v1/waitlist/{entry_id}", map[string]endpoint{http.MethodDelete: s.signedIn(s.withdrawWaitlist)})
}

func (s *Server) joinWaitlist(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	target, err := readSlotRequest(w, r)
	if err != nil {
		return err
	}
	entry, err := s.reservations.JoinWaitlist(r.Context(), principal.Actor, target)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusCreated, describeWaitEntry(entry))
}

func (s *Server) ownWaitlist(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	entries, err := s.reservations.OwnWaitlist(r.Context(), principal.Actor)
	if err != nil {
		return reservationProblem(err)
	}
	body := make([]waitEntryBody, 0, len(entries))
	for _, entry := range entries {
		body = append(body, describeWaitEntry(entry))
	}
	return writeJSON(w, http.StatusOK, body)
}

func (s *Server) withdrawWaitlist(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	id, err := reservations.ParseWaitlistID(r.PathValue("entry_id"))
	if err != nil {
		return reservationProblem(err)
	}
	if err := s.reservations.WithdrawWaitlist(r.Context(), principal.Actor, id); err != nil {
		return reservationProblem(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func describeWaitEntry(entry reservations.WaitEntry) waitEntryBody {
	return waitEntryBody{ID: entry.ID, RoomID: entry.RoomID, Start: formatInstant(entry.Start)}
}
