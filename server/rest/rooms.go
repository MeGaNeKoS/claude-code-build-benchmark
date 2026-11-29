package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	roomIDPathValue          = "roomID"
	openingHoursKey          = "opening_hours"
	roomCapacityKey          = "capacity"
	capacityNotIntegerDetail = "must be a whole number"
	dayMissingDetail         = "every weekday needs an entry, null for a closed day"
	dayIncompleteDetail      = "needs both open and close hours"
)

type roomRequest struct {
	Name         string                   `json:"name"`
	Capacity     json.RawMessage          `json:"capacity"`
	OpeningHours map[string]*dayHoursJSON `json:"opening_hours"`
}

type dayHoursJSON struct {
	Open  *int `json:"open"`
	Close *int `json:"close"`
}

type roomResponse struct {
	ID           int64                        `json:"id"`
	Name         string                       `json:"name"`
	Capacity     int                          `json:"capacity"`
	OpeningHours map[string]*dayHoursResponse `json:"opening_hours"`
}

type dayHoursResponse struct {
	Open  int `json:"open"`
	Close int `json:"close"`
}

type roomListResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

type roomsHandler struct {
	service *booking.Service
	logger  *slog.Logger
}

func (h roomsHandler) create(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	input, err := readRoomInput(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	room, err := h.service.CreateRoom(r.Context(), caller, input)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusCreated, toRoomResponse(room))
}

func (h roomsHandler) edit(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	id, err := parseRoomID(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	input, err := readRoomInput(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	room, err := h.service.EditRoom(r.Context(), caller, booking.RoomEdit{ID: id, Input: input})
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusOK, toRoomResponse(room))
}

func (h roomsHandler) remove(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	id, err := parseRoomID(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	if err := h.service.DeleteRoom(r.Context(), caller, id); err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readRoomInput(r *http.Request) (booking.RoomInput, error) {
	var request roomRequest
	if err := decodeJSON(r, &request); err != nil {
		return booking.RoomInput{}, err
	}
	input, decoded, err := toRoomInput(request)
	if err != nil {
		return booking.RoomInput{}, err
	}
	if len(decoded) > 0 {
		return booking.RoomInput{}, roomValidationError(input, decoded)
	}
	return input, nil
}

func (h roomsHandler) list(w http.ResponseWriter, r *http.Request, _ accounts.Caller) {
	rooms, err := h.service.ListRooms(r.Context())
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	responses := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		responses = append(responses, toRoomResponse(room))
	}
	h.writeBody(w, r, http.StatusOK, roomListResponse{Rooms: responses})
}

func (h roomsHandler) get(w http.ResponseWriter, r *http.Request, _ accounts.Caller) {
	id, err := parseRoomID(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	room, err := h.service.GetRoom(r.Context(), id)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	h.writeBody(w, r, http.StatusOK, toRoomResponse(room))
}

func (h roomsHandler) writeBody(w http.ResponseWriter, r *http.Request, status int, body any) {
	if err := writeJSON(w, status, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}

func roomValidationError(input booking.RoomInput, decoded []booking.FieldError) error {
	var ruled *booking.ValidationError
	if !errors.As(booking.CheckRoomInput(input), &ruled) {
		return &booking.ValidationError{Fields: decoded}
	}
	decodedFields := make(map[string]bool, len(decoded))
	for _, entry := range decoded {
		decodedFields[entry.Field] = true
	}
	fields := make([]booking.FieldError, 0, len(ruled.Fields)+len(decoded))
	for _, entry := range ruled.Fields {
		if !decodedFields[entry.Field] {
			fields = append(fields, entry)
		}
	}
	return &booking.ValidationError{Fields: append(fields, decoded...)}
}

func toRoomInput(request roomRequest) (booking.RoomInput, []booking.FieldError, error) {
	var decoded []booking.FieldError
	capacity, err := strconv.Atoi(string(request.Capacity))
	if err != nil {
		decoded = append(decoded, booking.FieldError{Field: roomCapacityKey, Reason: capacityNotIntegerDetail})
	}
	hours, hoursErrors, err := toWeeklyHours(request.OpeningHours)
	if err != nil {
		return booking.RoomInput{}, nil, err
	}
	decoded = append(decoded, hoursErrors...)
	return booking.RoomInput{Name: request.Name, Capacity: capacity, Hours: hours}, decoded, nil
}

func toWeeklyHours(days map[string]*dayHoursJSON) (booking.WeeklyHours, []booking.FieldError, error) {
	for name := range days {
		if !isWeekdayName(name) {
			return booking.WeeklyHours{}, nil, requestInvalidProblem()
		}
	}
	var hours booking.WeeklyHours
	var fieldErrors []booking.FieldError
	for index := range hours {
		name := booking.WeekdayName(time.Weekday(index))
		entry, present := days[name]
		if !present {
			fieldErrors = append(fieldErrors, dayFieldError(name, dayMissingDetail))
			continue
		}
		if entry != nil && (entry.Open == nil || entry.Close == nil) {
			fieldErrors = append(fieldErrors, dayFieldError(name, dayIncompleteDetail))
			continue
		}
		hours[index] = dayHoursFrom(entry)
	}
	return hours, fieldErrors, nil
}

func dayFieldError(day, reason string) booking.FieldError {
	return booking.FieldError{Field: openingHoursKey + "." + day, Reason: reason}
}

func isWeekdayName(name string) bool {
	for day := time.Sunday; day <= time.Saturday; day++ {
		if booking.WeekdayName(day) == name {
			return true
		}
	}
	return false
}

func dayHoursFrom(entry *dayHoursJSON) booking.DayHours {
	if entry == nil {
		return booking.DayHours{Closed: true}
	}
	return booking.DayHours{Open: *entry.Open, Close: *entry.Close}
}

func toRoomResponse(room booking.Room) roomResponse {
	openingHours := make(map[string]*dayHoursResponse, len(room.Hours))
	for index, day := range room.Hours {
		openingHours[booking.WeekdayName(time.Weekday(index))] = dayHoursResponseFrom(day)
	}
	return roomResponse{ID: int64(room.ID), Name: room.Name, Capacity: room.Capacity, OpeningHours: openingHours}
}

func dayHoursResponseFrom(day booking.DayHours) *dayHoursResponse {
	if day.Closed {
		return nil
	}
	return &dayHoursResponse{Open: day.Open, Close: day.Close}
}

func parseRoomID(r *http.Request) (booking.RoomID, error) {
	return parseRoomIDValue(r.PathValue(roomIDPathValue))
}

func parseRoomIDValue(raw string) (booking.RoomID, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, booking.ErrRoomNotFound
	}
	return booking.RoomID(value), nil
}
