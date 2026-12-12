package rest

import (
	"errors"
	"net/http"
	"room-booking/services/accounts"
	"room-booking/services/booking"
	"strconv"
)

type roomAPI struct{ service *booking.Service }

func (s *Server) Booking(service *booking.Service) {
	api := roomAPI{service}
	s.route("/v1/admin/bookings.csv", methods{"GET": s.admin(api.export)})
	s.route("/v1/waitlist", methods{"GET": s.member(api.waits), "POST": s.member(api.join)})
	s.route("/v1/waitlist/{id}", methods{"DELETE": s.member(api.withdraw)})
	s.route("/v1/bookings", methods{"GET": s.member(api.bookings), "POST": s.member(api.reserve)})
	s.route("/v1/bookings/{id}", methods{"GET": s.member(api.booking), "PATCH": s.member(api.move), "DELETE": s.member(api.cancel)})
	s.route("/v1/rooms/{id}/schedule", methods{"GET": s.member(api.schedule)})
	s.route("/v1/rooms/availability", methods{"GET": s.member(api.availability)})
	s.route("/v1/rooms", methods{"GET": s.member(api.rooms), "POST": s.admin(api.saveRoom)})
	s.route("/v1/rooms/{id}", methods{"GET": s.member(api.room), "PATCH": s.admin(api.saveRoom), "DELETE": s.admin(api.retire)})
}

func bookingFailure(err error) error {
	f, ok := errors.AsType[*booking.Refusal](err)
	if !ok {
		return err
	}
	if f.Field != "" {
		return invalid(f.Field, f.Code, f.Detail)
	}
	if f.Code == "not_found" {
		return refusal(404, f.Code, f.Detail)
	}
	return refusal(409, f.Code, f.Detail)
}

func resourceID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, invalid("id", "invalid_id", "Use a positive integer ID.")
	}
	return id, nil
}

func roomView(room booking.Room) map[string]any {
	hours := make([]map[string]int, 0, len(room.Hours))
	for _, h := range room.Hours {
		hours = append(hours, map[string]int{"weekday": h.Weekday, "start": h.Start, "end": h.End})
	}
	return map[string]any{"id": room.ID, "name": room.Name, "capacity": room.Capacity, "opening_hours": hours}
}

func (api roomAPI) rooms(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	rooms, err := api.service.Rooms(r.Context())
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 200, roomViews(rooms))
}

func roomViews(rooms []booking.Room) []map[string]any {
	views := make([]map[string]any, 0, len(rooms))
	for _, room := range rooms {
		views = append(views, roomView(room))
	}
	return views
}

func (api roomAPI) room(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	room, err := api.service.Room(r.Context(), id)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, 200, roomView(room))
}

type periodInput struct {
	Weekday *int `json:"weekday"`
	Start   *int `json:"start"`
	End     *int `json:"end"`
}

type roomInput struct {
	Name     *string        `json:"name"`
	Capacity *int           `json:"capacity"`
	Hours    *[]periodInput `json:"opening_hours"`
}

func (body roomInput) change() (booking.RoomChange, error) {
	change := booking.RoomChange{Name: body.Name, Capacity: body.Capacity}
	if body.Hours == nil {
		return change, nil
	}
	hours := make([]booking.Period, 0, len(*body.Hours))
	for _, h := range *body.Hours {
		if h.Weekday == nil || h.Start == nil || h.End == nil {
			return change, invalid("opening_hours", "missing_period_field", "Each interval needs weekday, start and end.")
		}
		hours = append(hours, booking.Period{Weekday: *h.Weekday, Start: *h.Start, End: *h.End})
	}
	change.Hours = &hours
	return change, nil
}

func (api roomAPI) saveRoom(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	var body roomInput
	if err := decode(r, &body); err != nil {
		return err
	}
	change, err := body.change()
	if err != nil {
		return err
	}
	status := 201
	if r.Method == "PATCH" {
		status = 200
		change.ID, err = resourceID(r)
		if err != nil {
			return err
		}
	}
	room, err := api.service.SaveRoom(r.Context(), change)
	if err != nil {
		return bookingFailure(err)
	}
	return send(w, status, roomView(room))
}

func (api roomAPI) retire(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	if err = api.service.Retire(r.Context(), id); err != nil {
		return bookingFailure(err)
	}
	w.WriteHeader(204)
	return nil
}
