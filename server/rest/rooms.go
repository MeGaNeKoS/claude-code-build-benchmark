package rest

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"time"

	"roombooking/services/booking"
)

const (
	openingHoursFieldPrefix = "opening_hours."
	openEdge                = "open"
	closeEdge               = "close"
	invalidHourCode         = "invalid_hour"
	wholeHourLimit          = math.MaxInt32
)

var errHourNotNumber = errors.New("an hour must be a JSON number")

type roomRequest struct {
	Name         string      `json:"name"`
	Capacity     int         `json:"capacity"`
	OpeningHours weekRequest `json:"opening_hours"`
}

type weekRequest struct {
	Monday    *dayRequest `json:"monday"`
	Tuesday   *dayRequest `json:"tuesday"`
	Wednesday *dayRequest `json:"wednesday"`
	Thursday  *dayRequest `json:"thursday"`
	Friday    *dayRequest `json:"friday"`
	Saturday  *dayRequest `json:"saturday"`
	Sunday    *dayRequest `json:"sunday"`
}

type dayRequest struct {
	Open  hourNumber `json:"open"`
	Close hourNumber `json:"close"`
}

type hourNumber struct {
	literal json.Number
}

func (h *hourNumber) UnmarshalJSON(data []byte) error {
	if !startsLikeNumber(data) {
		return errHourNotNumber
	}
	return json.Unmarshal(data, &h.literal)
}

func startsLikeNumber(data []byte) bool {
	return len(data) > 0 && (data[0] == '-' || (data[0] >= '0' && data[0] <= '9'))
}

func (h hourNumber) hour() (booking.Hour, bool) {
	value, err := h.literal.Float64()
	if err != nil || value != math.Trunc(value) || math.Abs(value) > wholeHourLimit {
		return 0, false
	}
	return booking.Hour(value), true
}

type namedDay struct {
	key     string
	weekday time.Weekday
	hours   *dayRequest
}

func (w weekRequest) namedDays() []namedDay {
	return []namedDay{
		{"monday", time.Monday, w.Monday},
		{"tuesday", time.Tuesday, w.Tuesday},
		{"wednesday", time.Wednesday, w.Wednesday},
		{"thursday", time.Thursday, w.Thursday},
		{"friday", time.Friday, w.Friday},
		{"saturday", time.Saturday, w.Saturday},
		{"sunday", time.Sunday, w.Sunday},
	}
}

type roomResponse struct {
	ID           booking.RoomID `json:"id"`
	Name         string         `json:"name"`
	Capacity     int            `json:"capacity"`
	OpeningHours weekResponse   `json:"opening_hours"`
	CreatedAt    string         `json:"created_at"`
}

type weekResponse struct {
	Monday    *dayResponse `json:"monday"`
	Tuesday   *dayResponse `json:"tuesday"`
	Wednesday *dayResponse `json:"wednesday"`
	Thursday  *dayResponse `json:"thursday"`
	Friday    *dayResponse `json:"friday"`
	Saturday  *dayResponse `json:"saturday"`
	Sunday    *dayResponse `json:"sunday"`
}

type dayResponse struct {
	Open  booking.Hour `json:"open"`
	Close booking.Hour `json:"close"`
}

type roomsResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

func registerRoomRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	admin := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, requireAdmin(h)) }
	mux.Handle("POST /v1/rooms", admin(createRoom(deps)))
	mux.Handle("GET /v1/rooms", signedIn(listRooms(deps)))
	mux.Handle("GET /v1/rooms/{id}", signedIn(getRoom(deps)))
	mux.Handle("PUT /v1/rooms/{id}", admin(replaceRoom(deps)))
	mux.Handle("DELETE /v1/rooms/{id}", admin(deleteRoom(deps)))
}

func createRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body roomRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		input, err := toRoomInput(body)
		if err != nil {
			return err
		}
		room, err := deps.Booking.CreateRoom(r.Context(), input)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toRoomResponse(room, deps.Location))
	}
}

func listRooms(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		rooms, err := deps.Booking.Rooms(r.Context())
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toRoomsResponse(rooms, deps.Location))
	}
}

func getRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		room, err := deps.Booking.Room(r.Context(), booking.RoomID(r.PathValue("id")))
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toRoomResponse(room, deps.Location))
	}
}

func replaceRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body roomRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		input, err := toRoomInput(body)
		if err != nil {
			return err
		}
		room, err := deps.Booking.ReplaceRoom(r.Context(), booking.RoomID(r.PathValue("id")), input)
		if err != nil {
			return strandedSlotsAppError(err, deps.Location)
		}
		return writeJSON(w, http.StatusOK, toRoomResponse(room, deps.Location))
	}
}

func deleteRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if err := deps.Booking.DeleteRoom(r.Context(), booking.RoomID(r.PathValue("id"))); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func toRoomInput(body roomRequest) (booking.RoomInput, error) {
	hours, problems := openingHoursOf(body.OpeningHours)
	if len(problems) > 0 {
		return booking.RoomInput{}, newAppError(ValidationFailed, validationDetail, problems...)
	}
	return booking.RoomInput{Name: body.Name, Capacity: body.Capacity, Hours: hours}, nil
}

func openingHoursOf(week weekRequest) (booking.OpeningHours, []FieldError) {
	hours := booking.OpeningHours{}
	var problems []FieldError
	for _, day := range week.namedDays() {
		if day.hours == nil {
			continue
		}
		dayHours, dayProblems := dayHoursOf(day)
		problems = append(problems, dayProblems...)
		if len(dayProblems) == 0 {
			hours[day.weekday] = dayHours
		}
	}
	return hours, problems
}

func dayHoursOf(day namedDay) (booking.DayHours, []FieldError) {
	var problems []FieldError
	open, openValid := day.hours.Open.hour()
	if !openValid {
		problems = append(problems, newFieldError(openingHoursFieldPrefix+day.key+"."+openEdge, invalidHourCode))
	}
	closeHour, closeValid := day.hours.Close.hour()
	if !closeValid {
		problems = append(problems, newFieldError(openingHoursFieldPrefix+day.key+"."+closeEdge, invalidHourCode))
	}
	return booking.DayHours{Open: open, Close: closeHour}, problems
}

func toRoomResponse(room booking.Room, location *time.Location) roomResponse {
	return roomResponse{
		ID:           room.ID,
		Name:         room.Name,
		Capacity:     room.Capacity,
		OpeningHours: toWeekResponse(room.Hours),
		CreatedAt:    formatInstant(room.CreatedAt, location),
	}
}

func toRoomsResponse(rooms []booking.Room, location *time.Location) roomsResponse {
	responses := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		responses = append(responses, toRoomResponse(room, location))
	}
	return roomsResponse{Rooms: responses}
}

func toWeekResponse(hours booking.OpeningHours) weekResponse {
	return weekResponse{
		Monday:    toDayResponse(hours, time.Monday),
		Tuesday:   toDayResponse(hours, time.Tuesday),
		Wednesday: toDayResponse(hours, time.Wednesday),
		Thursday:  toDayResponse(hours, time.Thursday),
		Friday:    toDayResponse(hours, time.Friday),
		Saturday:  toDayResponse(hours, time.Saturday),
		Sunday:    toDayResponse(hours, time.Sunday),
	}
}

func toDayResponse(hours booking.OpeningHours, day time.Weekday) *dayResponse {
	dayHours, open := hours[day]
	if !open {
		return nil
	}
	return &dayResponse{Open: dayHours.Open, Close: dayHours.Close}
}
