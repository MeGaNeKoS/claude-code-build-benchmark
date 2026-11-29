package rest

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"

	schedulingservice "roombooking/services/scheduling"
)

const roomIDPathParameter = "room_id"

type hourRangeBody struct {
	Open  *int `json:"open"`
	Close *int `json:"close"`
}

type roomSpecBody struct {
	Name     *string                  `json:"name"`
	Capacity *int                     `json:"capacity"`
	Hours    map[string]hourRangeBody `json:"hours"`
}

type hourRangeResponse struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomResponse struct {
	ID       int64                        `json:"id"`
	Name     string                       `json:"name"`
	Capacity int                          `json:"capacity"`
	Hours    map[string]hourRangeResponse `json:"hours"`
}

type roomListResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

func createRoomHandler(service *schedulingservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body roomSpecBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := roomSpecRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.CreateRoom(r.Context(), request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, roomResponseFrom(room))
	}
}

func listRoomsHandler(service *schedulingservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms, err := service.ListRooms(r.Context())
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		responses := make([]roomResponse, 0, len(rooms))
		for _, room := range rooms {
			responses = append(responses, roomResponseFrom(room))
		}
		writeJSON(w, r, http.StatusOK, roomListResponse{Rooms: responses})
	}
}

func getRoomHandler(service *schedulingservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := roomIDFromPath(r)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.GetRoom(r.Context(), id)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, roomResponseFrom(room))
	}
}

func updateRoomHandler(service *schedulingservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := roomIDFromPath(r)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		var body roomSpecBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := roomSpecRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.UpdateRoom(r.Context(), id, request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, roomResponseFrom(room))
	}
}

func deleteRoomHandler(service *schedulingservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := roomIDFromPath(r)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		if err := service.DeleteRoom(r.Context(), id); err != nil {
			WriteProblem(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func roomSpecRequestFrom(body roomSpecBody) (schedulingservice.RoomSpecRequest, error) {
	if body.Name == nil {
		return schedulingservice.RoomSpecRequest{}, missingFieldError("name")
	}
	if body.Capacity == nil {
		return schedulingservice.RoomSpecRequest{}, missingFieldError("capacity")
	}
	if body.Hours == nil {
		return schedulingservice.RoomSpecRequest{}, missingFieldError("hours")
	}
	hours := make(map[string]schedulingservice.HourRange, len(body.Hours))
	for _, day := range slices.Sorted(maps.Keys(body.Hours)) {
		span, err := hourRangeFrom(day, body.Hours[day])
		if err != nil {
			return schedulingservice.RoomSpecRequest{}, err
		}
		hours[day] = span
	}
	return schedulingservice.RoomSpecRequest{
		Name:     *body.Name,
		Capacity: *body.Capacity,
		Hours:    hours,
	}, nil
}

func hourRangeFrom(day string, body hourRangeBody) (schedulingservice.HourRange, error) {
	if body.Open == nil {
		return schedulingservice.HourRange{}, missingFieldError(hoursField(day, "open"))
	}
	if body.Close == nil {
		return schedulingservice.HourRange{}, missingFieldError(hoursField(day, "close"))
	}
	return schedulingservice.HourRange{Open: *body.Open, Close: *body.Close}, nil
}

func hoursField(day string, bound string) string {
	return fmt.Sprintf("hours.%s.%s", day, bound)
}

func roomIDFromPath(r *http.Request) (schedulingservice.RoomID, error) {
	return parseRoomID(r.PathValue(roomIDPathParameter))
}

func parseRoomID(value string) (schedulingservice.RoomID, error) {
	parsed, err := strconv.ParseUint(value, 10, 63)
	if err != nil || parsed == 0 {
		return 0, schedulingservice.ErrRoomNotFound
	}
	return schedulingservice.RoomID(parsed), nil
}

func roomResponseFrom(room schedulingservice.Room) roomResponse {
	hours := make(map[string]hourRangeResponse, len(room.Hours))
	for day, span := range room.Hours {
		hours[schedulingservice.WeekdayName(day)] = hourRangeResponse{Open: span.Open, Close: span.Close}
	}
	return roomResponse{
		ID:       int64(room.ID),
		Name:     string(room.Name),
		Capacity: int(room.Capacity),
		Hours:    hours,
	}
}
