package rest

import (
	"net/http"
	"time"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

type roomInput struct {
	Name     string       `json:"name"`
	Capacity int64        `json:"capacity"`
	Ranges   []rangeInput `json:"ranges"`
}

type rangeInput struct {
	Weekday *int `json:"weekday"`
	Open    *int `json:"open"`
	Close   *int `json:"close"`
}

type roomBody struct {
	ID       reservations.RoomID `json:"id"`
	Name     string              `json:"name"`
	Capacity int64               `json:"capacity"`
}

type rangeBody struct {
	Weekday time.Weekday `json:"weekday"`
	Open    int          `json:"open"`
	Close   int          `json:"close"`
}

type roomDetailsBody struct {
	roomBody
	Ranges []rangeBody `json:"ranges"`
}

func (s *Server) registerRooms() {
	s.register("/v1/rooms", map[string]endpoint{
		http.MethodGet: s.signedIn(s.listRooms), http.MethodPost: s.signedIn(s.createRoom),
	})
	s.register("/v1/rooms/{room_id}", map[string]endpoint{
		http.MethodGet: s.signedIn(s.room), http.MethodPut: s.signedIn(s.editRoom), http.MethodDelete: s.signedIn(s.deleteRoom),
	})
	s.register("/v1/day", map[string]endpoint{http.MethodGet: s.signedIn(s.day)})
}

func (s *Server) listRooms(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	rooms, err := s.reservations.ListRooms(r.Context())
	if err != nil {
		return reservationProblem(err)
	}
	body := make([]roomBody, 0, len(rooms))
	for _, room := range rooms {
		body = append(body, describeRoom(room))
	}
	return writeJSON(w, http.StatusOK, body)
}

func (s *Server) room(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	id, err := reservations.ParseRoomID(r.PathValue("room_id"))
	if err != nil {
		return reservationProblem(err)
	}
	room, err := s.reservations.Room(r.Context(), id)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusOK, describeRoomDetails(room))
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	spec, err := decodeRoomSpec(w, r)
	if err != nil {
		return err
	}
	room, err := s.reservations.CreateRoom(r.Context(), principal.Actor, spec)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusCreated, describeRoomDetails(room))
}

func (s *Server) editRoom(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	id, err := reservations.ParseRoomID(r.PathValue("room_id"))
	if err != nil {
		closeUnreadBody(w, r)
		return reservationProblem(err)
	}
	spec, err := decodeRoomSpec(w, r)
	if err != nil {
		return err
	}
	room, err := s.reservations.EditRoom(r.Context(), principal.Actor, reservations.Room{ID: id, RoomSpec: spec})
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusOK, describeRoomDetails(room))
}

func (s *Server) deleteRoom(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	id, err := reservations.ParseRoomID(r.PathValue("room_id"))
	if err != nil {
		return reservationProblem(err)
	}
	if err := s.reservations.DeleteRoom(r.Context(), principal.Actor, id); err != nil {
		return reservationProblem(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func decodeRoomSpec(w http.ResponseWriter, r *http.Request) (reservations.RoomSpec, error) {
	var input roomInput
	if err := decodeJSON(w, r, &input); err != nil {
		return reservations.RoomSpec{}, err
	}
	spec, err := reservations.NewRoomSpec(reservations.RoomSpec{Name: input.Name, Capacity: input.Capacity, Ranges: decodeRanges(input.Ranges)})
	return spec, reservationProblem(err)
}

func decodeRanges(input []rangeInput) []reservations.OpeningRange {
	if input == nil {
		return nil
	}
	ranges := make([]reservations.OpeningRange, 0, len(input))
	for _, opening := range input {
		ranges = append(ranges, reservations.OpeningRange{
			Weekday: time.Weekday(rangeNumber(opening.Weekday)), Open: rangeNumber(opening.Open), Close: rangeNumber(opening.Close),
		})
	}
	return ranges
}

func rangeNumber(value *int) int {
	if value == nil {
		return -1
	}
	return *value
}

func describeRoom(room reservations.Room) roomBody {
	return roomBody{ID: room.ID, Name: room.Name, Capacity: room.Capacity}
}

func describeRoomDetails(room reservations.Room) roomDetailsBody {
	ranges := make([]rangeBody, 0, len(room.Ranges))
	for _, opening := range room.Ranges {
		ranges = append(ranges, rangeBody{Weekday: opening.Weekday, Open: opening.Open, Close: opening.Close})
	}
	return roomDetailsBody{roomBody: describeRoom(room), Ranges: ranges}
}
