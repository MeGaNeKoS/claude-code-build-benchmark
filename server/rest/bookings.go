package rest

import (
	"net/http"
	"room-booking/services/accounts"
	"room-booking/services/booking"
	"strconv"
)

const (
	defaultLimit = 50
	maxLimit     = 200
)

func pageFor(r *http.Request, user accounts.Principal) (booking.Page, error) {
	q := r.URL.Query()
	page := booking.Page{OwnerID: user.ID, Limit: defaultLimit}
	if q.Has("after") {
		after, err := strconv.ParseInt(q.Get("after"), 10, 64)
		if err != nil || after < 0 {
			return page, invalid("after", "invalid_cursor", "Use a nonnegative ID cursor.")
		}
		page.After = after
	}
	if q.Has("limit") {
		limit, err := strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > maxLimit {
			return page, invalid("limit", "invalid_limit", "Use a limit of 1 to 200.")
		}
		page.Limit = limit
	}
	return page, nil
}

func (api roomAPI) readSlot(r *http.Request, user accounts.Principal) (booking.Request, error) {
	var body struct {
		RoomID int64  `json:"room_id"`
		Start  string `json:"start"`
	}
	if err := decode(r, &body); err != nil {
		return booking.Request{}, err
	}
	if body.RoomID < 1 {
		return booking.Request{}, invalid("room_id", "invalid_room", "Provide a positive room ID.")
	}
	start, err := api.service.ParseStart(body.Start)
	if err != nil {
		return booking.Request{}, bookingFailure(err)
	}
	return booking.Request{OwnerID: user.ID, Slot: booking.Slot{RoomID: body.RoomID, Start: start}}, nil
}

func reservationView(item booking.Reservation) map[string]any {
	return map[string]any{"id": item.ID, "room_id": item.RoomID, "start": item.Start, "end": item.End(), "status": item.Status, "created_at": item.Created, "cancelled_at": item.CancelledAt}
}

func (api roomAPI) reserve(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	request, err := api.readSlot(r, user)
	if err != nil {
		return err
	}
	item, err := api.service.Reserve(r.Context(), request)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 201, reservationView(item))
}

func (api roomAPI) booking(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	item, err := api.service.Booking(r.Context(), booking.Ownership{ID: id, OwnerID: user.ID})
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 200, reservationView(item))
}

func (api roomAPI) bookings(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	page, err := pageFor(r, user)
	if err != nil {
		return err
	}
	items, err := api.service.Personal(r.Context(), page)
	if err != nil {
		return bookingFailure(err)
	}
	views := make([]map[string]any, 0, len(items))
	for _, item := range items {
		views = append(views, reservationView(item))
	}
	return send(w, 200, views)
}
