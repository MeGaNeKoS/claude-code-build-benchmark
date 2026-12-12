package rest

import (
	"net/http"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

type slotInput struct {
	RoomID reservations.RoomID `json:"room_id"`
	Start  string              `json:"start"`
}

type bookingBody struct {
	ID          reservations.BookingID     `json:"id"`
	RoomID      reservations.RoomID        `json:"room_id"`
	Start       string                     `json:"start"`
	End         string                     `json:"end"`
	CreatedAt   string                     `json:"created_at"`
	Status      reservations.BookingStatus `json:"status"`
	CancelledAt *string                    `json:"cancelled_at"`
}

func (s *Server) registerBookings() {
	s.register("/v1/bookings", map[string]endpoint{
		http.MethodGet: s.signedIn(s.ownBookings), http.MethodPost: s.signedIn(s.book),
	})
	s.register("/v1/bookings/{booking_id}", map[string]endpoint{http.MethodDelete: s.signedIn(s.cancelBooking)})
	s.register("/v1/bookings/{booking_id}/slot", map[string]endpoint{http.MethodPut: s.signedIn(s.reschedule)})
}

func (s *Server) book(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	target, err := readSlotRequest(w, r)
	if err != nil {
		return err
	}
	booking, err := s.reservations.Book(r.Context(), principal.Actor, target)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusCreated, describeBooking(booking))
}

func (s *Server) ownBookings(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	bookings, err := s.reservations.OwnBookings(r.Context(), principal.Actor)
	if err != nil {
		return reservationProblem(err)
	}
	body := make([]bookingBody, 0, len(bookings))
	for _, booking := range bookings {
		body = append(body, describeBooking(booking))
	}
	return writeJSON(w, http.StatusOK, body)
}

func (s *Server) cancelBooking(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	id, err := reservations.ParseBookingID(r.PathValue("booking_id"))
	if err != nil {
		return reservationProblem(err)
	}
	if err := s.reservations.CancelBooking(r.Context(), principal.Actor, id); err != nil {
		return reservationProblem(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) reschedule(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	id, err := reservations.ParseBookingID(r.PathValue("booking_id"))
	if err != nil {
		closeUnreadBody(w, r)
		return reservationProblem(err)
	}
	target, err := readSlotRequest(w, r)
	if err != nil {
		return err
	}
	booking, err := s.reservations.Reschedule(r.Context(), principal.Actor, id, target)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusOK, describeBooking(booking))
}

func readSlotRequest(w http.ResponseWriter, r *http.Request) (reservations.SlotRequest, error) {
	var input slotInput
	if err := decodeJSON(w, r, &input); err != nil {
		return reservations.SlotRequest{}, err
	}
	target, err := reservations.NewSlotRequest(input.RoomID, input.Start)
	return target, reservationProblem(err)
}

func describeBooking(booking reservations.Booking) bookingBody {
	body := bookingBody{
		ID: booking.ID, RoomID: booking.RoomID, Start: formatInstant(booking.Start), End: formatInstant(booking.End),
		CreatedAt: formatInstant(booking.CreatedAt), Status: booking.Status,
	}
	if booking.CancelledAt != nil {
		cancelled := formatInstant(*booking.CancelledAt)
		body.CancelledAt = &cancelled
	}
	return body
}
