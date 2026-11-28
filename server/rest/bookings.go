package rest

import (
	"net/http"
	"net/url"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	bookingRoomField    = "room_id"
	bookingStartField   = "start"
	dayViewDateField    = "date"
	myBookingsFromField = "from"
	myBookingsToField   = "to"
	requiredCode        = "required"
	invalidInstantCode  = "invalid_instant"
	invalidDateCode     = "invalid_date"
)

type bookingRequest struct {
	RoomID string `json:"room_id"`
	Start  string `json:"start"`
}

type bookingResponse struct {
	ID          booking.BookingID `json:"id"`
	RoomID      booking.RoomID    `json:"room_id"`
	Start       string            `json:"start"`
	End         string            `json:"end"`
	State       booking.State     `json:"state"`
	CreatedAt   string            `json:"created_at"`
	CancelledAt *string           `json:"cancelled_at"`
}

type seatSlotResponse struct {
	Start    string `json:"start"`
	End      string `json:"end"`
	Capacity int    `json:"capacity"`
	Taken    int    `json:"taken"`
}

type adminSlotResponse struct {
	seatSlotResponse
	Bookings []slotBookingResponse `json:"bookings"`
}

type slotBookingResponse struct {
	ID    booking.BookingID `json:"id"`
	Email accounts.Email    `json:"email"`
}

type dayViewResponse[Slot any] struct {
	RoomID booking.RoomID `json:"room_id"`
	Date   string         `json:"date"`
	Slots  []Slot         `json:"slots"`
}

type myBookingResponse struct {
	ID          booking.BookingID `json:"id"`
	RoomID      booking.RoomID    `json:"room_id"`
	RoomName    string            `json:"room_name"`
	Start       string            `json:"start"`
	End         string            `json:"end"`
	State       booking.State     `json:"state"`
	CreatedAt   string            `json:"created_at"`
	CancelledAt *string           `json:"cancelled_at"`
}

type myBookingsResponse struct {
	Bookings []myBookingResponse `json:"bookings"`
}

func registerBookingRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	mux.Handle("POST /v1/bookings", signedIn(createBooking(deps)))
	mux.Handle("POST /v1/bookings/{id}/cancel", signedIn(cancelBooking(deps)))
	mux.Handle("POST /v1/bookings/{id}/reschedule", signedIn(rescheduleBooking(deps)))
	mux.Handle("GET /v1/rooms/{id}/slots", signedIn(roomDayView(deps)))
	mux.Handle("GET /v1/me/bookings", signedIn(myBookings(deps)))
}

func createBooking(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		var body bookingRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		roomID, start, err := bookingTarget(body)
		if err != nil {
			return err
		}
		created, err := deps.Booking.Book(r.Context(), caller, roomID, start)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toBookingResponse(created, deps.Location))
	}
}

func cancelBooking(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		cancelled, err := deps.Booking.CancelBooking(r.Context(), caller, booking.BookingID(r.PathValue("id")))
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toBookingResponse(cancelled, deps.Location))
	}
}

func rescheduleBooking(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		var body bookingRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		roomID, start, err := bookingTarget(body)
		if err != nil {
			return err
		}
		moved, err := deps.Booking.RescheduleBooking(r.Context(), caller, booking.BookingID(r.PathValue("id")), roomID, start)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toBookingResponse(moved, deps.Location))
	}
}

func roomDayView(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		query := r.URL.Query()
		date, problem := dateParam(query, dayViewDateField)
		if problem != nil {
			return newAppError(ValidationFailed, validationDetail, *problem)
		}
		roomID := booking.RoomID(r.PathValue("id"))
		slots, err := deps.Booking.DayView(r.Context(), caller, roomID, date)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toDayViewResponse(roomID, query.Get(dayViewDateField), slots, caller, deps.Location))
	}
}

func myBookings(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		from, to, err := rangeParams(r.URL.Query())
		if err != nil {
			return err
		}
		listings, err := deps.Booking.MyBookings(r.Context(), caller, from, to)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toMyBookingsResponse(listings, deps.Location))
	}
}

func bookingTarget(body bookingRequest) (booking.RoomID, time.Time, error) {
	var problems []FieldError
	if body.RoomID == "" {
		problems = append(problems, newFieldError(bookingRoomField, requiredCode))
	}
	start, err := time.Parse(time.RFC3339, body.Start)
	if err != nil {
		problems = append(problems, newFieldError(bookingStartField, invalidInstantCode))
	}
	if len(problems) > 0 {
		return "", time.Time{}, newAppError(ValidationFailed, validationDetail, problems...)
	}
	return booking.RoomID(body.RoomID), start, nil
}

func rangeParams(query url.Values) (*booking.LocalDate, *booking.LocalDate, error) {
	from, fromProblem := optionalDateParam(query, myBookingsFromField)
	to, toProblem := optionalDateParam(query, myBookingsToField)
	var problems []FieldError
	problems = appendProblem(problems, fromProblem)
	problems = appendProblem(problems, toProblem)
	if len(problems) > 0 {
		return nil, nil, newAppError(ValidationFailed, validationDetail, problems...)
	}
	return from, to, nil
}

func appendProblem(problems []FieldError, problem *FieldError) []FieldError {
	if problem == nil {
		return problems
	}
	return append(problems, *problem)
}

func optionalDateParam(query url.Values, name string) (*booking.LocalDate, *FieldError) {
	if !query.Has(name) {
		return nil, nil
	}
	date, problem := dateParam(query, name)
	if problem != nil {
		return nil, problem
	}
	return &date, nil
}

func dateParam(query url.Values, name string) (booking.LocalDate, *FieldError) {
	date, err := booking.ParseLocalDate(query.Get(name))
	if err != nil {
		problem := newFieldError(name, invalidDateCode)
		return booking.LocalDate{}, &problem
	}
	return date, nil
}

func toBookingResponse(created booking.Booking, location *time.Location) bookingResponse {
	return bookingResponse{
		ID:          created.ID,
		RoomID:      created.RoomID,
		Start:       formatInstant(created.Start, location),
		End:         formatInstant(created.End(), location),
		State:       created.State,
		CreatedAt:   formatInstant(created.CreatedAt, location),
		CancelledAt: optionalInstant(created.CancelledAt, location),
	}
}

func toDayViewResponse(roomID booking.RoomID, date string, slots []booking.DaySlot, caller accounts.Caller, location *time.Location) any {
	if caller.Role != accounts.RoleAdmin {
		return dayViewResponse[seatSlotResponse]{RoomID: roomID, Date: date, Slots: toSeatSlots(slots, location)}
	}
	return dayViewResponse[adminSlotResponse]{RoomID: roomID, Date: date, Slots: toAdminSlots(slots, location)}
}

func toSeatSlots(slots []booking.DaySlot, location *time.Location) []seatSlotResponse {
	responses := make([]seatSlotResponse, 0, len(slots))
	for _, slot := range slots {
		responses = append(responses, toSeatSlot(slot, location))
	}
	return responses
}

func toAdminSlots(slots []booking.DaySlot, location *time.Location) []adminSlotResponse {
	responses := make([]adminSlotResponse, 0, len(slots))
	for _, slot := range slots {
		responses = append(responses, toAdminSlot(slot, location))
	}
	return responses
}

func toSeatSlot(slot booking.DaySlot, location *time.Location) seatSlotResponse {
	return seatSlotResponse{
		Start:    formatInstant(slot.Start, location),
		End:      formatInstant(slot.End, location),
		Capacity: slot.Capacity,
		Taken:    slot.Taken,
	}
}

func toAdminSlot(slot booking.DaySlot, location *time.Location) adminSlotResponse {
	bookings := make([]slotBookingResponse, 0, len(slot.Bookings))
	for _, listed := range slot.Bookings {
		bookings = append(bookings, slotBookingResponse{ID: listed.ID, Email: listed.Email})
	}
	return adminSlotResponse{seatSlotResponse: toSeatSlot(slot, location), Bookings: bookings}
}

func toMyBookingsResponse(listings []booking.BookingListing, location *time.Location) myBookingsResponse {
	responses := make([]myBookingResponse, 0, len(listings))
	for _, listing := range listings {
		responses = append(responses, toMyBookingResponse(listing, location))
	}
	return myBookingsResponse{Bookings: responses}
}

func toMyBookingResponse(listing booking.BookingListing, location *time.Location) myBookingResponse {
	listed := listing.Booking
	return myBookingResponse{
		ID:          listed.ID,
		RoomID:      listed.RoomID,
		RoomName:    listing.RoomName,
		Start:       formatInstant(listed.Start, location),
		End:         formatInstant(listed.End(), location),
		State:       listed.State,
		CreatedAt:   formatInstant(listed.CreatedAt, location),
		CancelledAt: optionalInstant(listed.CancelledAt, location),
	}
}

func optionalInstant(moment time.Time, location *time.Location) *string {
	if moment.IsZero() {
		return nil
	}
	formatted := formatInstant(moment, location)
	return &formatted
}
