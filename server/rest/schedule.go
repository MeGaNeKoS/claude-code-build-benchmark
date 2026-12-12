package rest

import (
	"net/http"
	"room-booking/services/accounts"
	"room-booking/services/booking"
)

func (api roomAPI) schedule(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	slots, err := api.service.Schedule(r.Context(), booking.ScheduleQuery{RoomID: id, Date: r.URL.Query().Get("date"), Viewer: user})
	if err != nil {
		return bookingFailure(err)
	}
	views := make([]map[string]any, 0, len(slots))
	for _, slot := range slots {
		view := map[string]any{"start": slot.Start, "end": slot.End(), "capacity": slot.Capacity, "taken": slot.Taken}
		if slot.Emails != nil {
			view["emails"] = slot.Emails
		}
		views = append(views, view)
	}
	return send(w, 200, views)
}

func (api roomAPI) availability(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	start, err := api.service.ParseStart(r.URL.Query().Get("start"))
	if err != nil {
		return bookingFailure(err)
	}
	rooms, err := api.service.Available(r.Context(), start)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 200, roomViews(rooms))
}
