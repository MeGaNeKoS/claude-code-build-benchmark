package rest

import (
	"net/http"
	"room-booking/services/accounts"
	"room-booking/services/booking"
)

func waitView(entry booking.Entry) map[string]any {
	return map[string]any{"id": entry.ID, "room_id": entry.RoomID, "start": entry.Start, "end": entry.End()}
}

func (api roomAPI) waits(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	page, err := pageFor(r, user)
	if err != nil {
		return err
	}
	entries, err := api.service.Waits(r.Context(), page)
	if err != nil {
		return bookingFailure(err)
	}
	views := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		views = append(views, waitView(entry))
	}
	return send(w, 200, views)
}

func (api roomAPI) join(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	request, err := api.readSlot(r, user)
	if err != nil {
		return err
	}
	entry, err := api.service.Join(r.Context(), request)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 201, waitView(entry))
}

func (api roomAPI) withdraw(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	if err := api.service.Withdraw(r.Context(), booking.Ownership{ID: id, OwnerID: user.ID}); err != nil {
		return bookingFailure(err)
	}
	w.WriteHeader(204)
	return nil
}
