package rest

import (
	"net/http"

	"room-booking/services/accounts"
	"room-booking/services/reservations"
)

type dayBody struct {
	Date  string        `json:"date"`
	Rooms []dayRoomBody `json:"rooms"`
}

type dayRoomBody struct {
	roomBody
	Slots []slotBody `json:"slots"`
}

type slotBody struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Count int64  `json:"count"`
}

func (s *Server) day(w http.ResponseWriter, r *http.Request, _ accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	filter, err := readDayFilter(r)
	if err != nil {
		return err
	}
	rooms, err := s.reservations.Day(r.Context(), filter)
	if err != nil {
		return reservationProblem(err)
	}
	return writeJSON(w, http.StatusOK, describeDay(filter.Date, rooms))
}

func readDayFilter(r *http.Request) (reservations.DayFilter, error) {
	query, err := readQuery(r, "date", "room_id")
	if err != nil {
		return reservations.DayFilter{}, err
	}
	date, err := reservations.ParseDate(query.Get("date"))
	if err != nil {
		return reservations.DayFilter{}, reservationProblem(err)
	}
	id, err := queryRoomID(query)
	if err != nil {
		return reservations.DayFilter{}, err
	}
	return reservations.DayFilter{Date: date, RoomID: id}, nil
}

func describeDay(date reservations.Date, rooms []reservations.DayRoom) dayBody {
	body := dayBody{Date: date.String(), Rooms: make([]dayRoomBody, 0, len(rooms))}
	for _, room := range rooms {
		slots := make([]slotBody, 0, len(room.Slots))
		for _, slot := range room.Slots {
			slots = append(slots, slotBody{Start: formatInstant(slot.Start), End: formatInstant(slot.End), Count: slot.Count})
		}
		body.Rooms = append(body.Rooms, dayRoomBody{roomBody: describeRoom(room.Room), Slots: slots})
	}
	return body
}
