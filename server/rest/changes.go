package rest

import (
	"net/http"
	"room-booking/services/accounts"
	"room-booking/services/booking"
)

func (api roomAPI) cancel(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	if err := api.service.Cancel(r.Context(), booking.Ownership{ID: id, OwnerID: user.ID}); err != nil {
		return bookingFailure(err)
	}
	w.WriteHeader(204)
	return nil
}

func (api roomAPI) move(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	request, err := api.readSlot(r, user)
	if err != nil {
		return err
	}
	item, err := api.service.Move(r.Context(), booking.Ownership{ID: id, OwnerID: user.ID}, request.Slot)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 200, reservationView(item))
}
