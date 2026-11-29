package rest

import (
	"net/http"
	"strconv"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	roomsPath       = "/rooms"
	roomPathPattern = roomsPath + "/{id}"
	roomIDParam     = "id"
	roomIDBits      = 63
	daysInWeek      = 7
)

type roomRequest struct {
	Name         *string                      `json:"name"`
	Capacity     *int                         `json:"capacity"`
	OpeningHours map[string]*hourRangeRequest `json:"opening_hours"`
}

type hourRangeRequest struct {
	Open  *int `json:"open"`
	Close *int `json:"close"`
}

type roomResponse struct {
	ID           int64                         `json:"id"`
	Name         string                        `json:"name"`
	Capacity     int                           `json:"capacity"`
	OpeningHours map[string]*hourRangeResponse `json:"opening_hours"`
}

type hourRangeResponse struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomListResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

func toRoomInput(request roomRequest) (scheduling.RoomInput, error) {
	if request.Name == nil || request.Capacity == nil {
		return scheduling.RoomInput{}, NewAppError(InvalidRequest, "name and capacity are required")
	}
	hours, err := toHourRanges(request.OpeningHours)
	if err != nil {
		return scheduling.RoomInput{}, err
	}
	return scheduling.RoomInput{Name: *request.Name, Capacity: *request.Capacity, Hours: hours}, nil
}

func toHourRanges(requests map[string]*hourRangeRequest) (map[string]*scheduling.HourRange, error) {
	hours := make(map[string]*scheduling.HourRange, len(requests))
	for day, request := range requests {
		if request == nil {
			hours[day] = nil
			continue
		}
		if request.Open == nil || request.Close == nil {
			return nil, NewAppError(InvalidRequest, "open and close are required for each open weekday")
		}
		hours[day] = &scheduling.HourRange{Open: *request.Open, Close: *request.Close}
	}
	return hours, nil
}

func toRoomResponse(room scheduling.Room) roomResponse {
	hours := make(map[string]*hourRangeResponse, daysInWeek)
	for day := time.Sunday; day <= time.Saturday; day++ {
		hours[scheduling.WeekdayName(day)] = toHourRangeResponse(room.Hours, day)
	}
	return roomResponse{
		ID:           int64(room.ID),
		Name:         string(room.Name),
		Capacity:     int(room.Capacity),
		OpeningHours: hours,
	}
}

func toHourRangeResponse(hours scheduling.OpeningHours, day time.Weekday) *hourRangeResponse {
	hourRange, open := hours[day]
	if !open {
		return nil
	}
	return &hourRangeResponse{Open: hourRange.Open, Close: hourRange.Close}
}

func toRoomResponses(rooms []scheduling.Room) []roomResponse {
	responses := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		responses = append(responses, toRoomResponse(room))
	}
	return responses
}

func roomIDOf(raw string) scheduling.RoomID {
	id, err := strconv.ParseUint(raw, 10, roomIDBits)
	if err != nil || id == 0 || strconv.FormatUint(id, 10) != raw {
		return 0
	}
	return scheduling.RoomID(id)
}

func parseRoomID(raw string) (scheduling.RoomID, error) {
	id := roomIDOf(raw)
	if id == 0 {
		return 0, scheduling.ErrRoomNotFound
	}
	return id, nil
}

func handleEditRoom(service *scheduling.Service, location *time.Location) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		var request roomRequest
		if err := decodeJSON(r, &request); err != nil {
			WriteProblem(w, r, err)
			return
		}
		input, err := toRoomInput(request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.EditRoom(r.Context(), caller, roomIDOf(r.PathValue(roomIDParam)), input)
		if err != nil {
			WriteProblem(w, r, strandedBookingsError(err, location))
			return
		}
		writeJSON(w, r, http.StatusOK, toRoomResponse(room))
	}
}

func handleDeleteRoom(service *scheduling.Service) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		if err := service.DeleteRoom(r.Context(), caller, roomIDOf(r.PathValue(roomIDParam))); err != nil {
			WriteProblem(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleCreateRoom(service *scheduling.Service) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		var request roomRequest
		if err := decodeJSON(r, &request); err != nil {
			WriteProblem(w, r, err)
			return
		}
		input, err := toRoomInput(request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.CreateRoom(r.Context(), caller, input)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, toRoomResponse(room))
	}
}

func handleListRooms(service *scheduling.Service) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, _ accounts.Caller) {
		rooms, err := service.ListRooms(r.Context())
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, roomListResponse{Rooms: toRoomResponses(rooms)})
	}
}

func handleGetRoom(service *scheduling.Service) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, _ accounts.Caller) {
		id, err := parseRoomID(r.PathValue(roomIDParam))
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		room, err := service.GetRoom(r.Context(), id)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusOK, toRoomResponse(room))
	}
}
