package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/scheduling"
)

const (
	problemContentType = "application/problem+json"
	invalidFieldCode   = "invalid"
)

type ProblemCode struct {
	Code   string
	Title  string
	Status int
	Type   string
}

var (
	RouteNotFound = ProblemCode{
		Code:   "route_not_found",
		Title:  "Route not found",
		Status: http.StatusNotFound,
		Type:   "urn:roombooking:problem:route-not-found",
	}
	MethodNotAllowed = ProblemCode{
		Code:   "method_not_allowed",
		Title:  "Method not allowed",
		Status: http.StatusMethodNotAllowed,
		Type:   "urn:roombooking:problem:method-not-allowed",
	}
	RequestTooLarge = ProblemCode{
		Code:   "request_too_large",
		Title:  "Request too large",
		Status: http.StatusRequestEntityTooLarge,
		Type:   "urn:roombooking:problem:request-too-large",
	}
	InternalError = ProblemCode{
		Code:   "internal_error",
		Title:  "Internal error",
		Status: http.StatusInternalServerError,
		Type:   "urn:roombooking:problem:internal-error",
	}
	NotReady = ProblemCode{
		Code:   "not_ready",
		Title:  "Not ready",
		Status: http.StatusServiceUnavailable,
		Type:   "urn:roombooking:problem:not-ready",
	}
	InvalidRequest = ProblemCode{
		Code:   "invalid_request",
		Title:  "Invalid request",
		Status: http.StatusBadRequest,
		Type:   "urn:roombooking:problem:invalid-request",
	}
	InvalidField = ProblemCode{
		Code:   "invalid_field",
		Title:  "Invalid field",
		Status: http.StatusBadRequest,
		Type:   "urn:roombooking:problem:invalid-field",
	}
	EmailTaken = ProblemCode{
		Code:   "email_taken",
		Title:  "Email taken",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:email-taken",
	}
	InvalidCredentials = ProblemCode{
		Code:   "invalid_credentials",
		Title:  "Invalid credentials",
		Status: http.StatusUnauthorized,
		Type:   "urn:roombooking:problem:invalid-credentials",
	}
	Unauthenticated = ProblemCode{
		Code:   "unauthenticated",
		Title:  "Unauthenticated",
		Status: http.StatusUnauthorized,
		Type:   "urn:roombooking:problem:unauthenticated",
	}
	SignInLocked = ProblemCode{
		Code:   "sign_in_locked",
		Title:  "Sign in locked",
		Status: http.StatusTooManyRequests,
		Type:   "urn:roombooking:problem:sign-in-locked",
	}
	Forbidden = ProblemCode{
		Code:   "forbidden",
		Title:  "Forbidden",
		Status: http.StatusForbidden,
		Type:   "urn:roombooking:problem:forbidden",
	}
	RoomNotFound = ProblemCode{
		Code:   "room_not_found",
		Title:  "Room not found",
		Status: http.StatusNotFound,
		Type:   "urn:roombooking:problem:room-not-found",
	}
	RoomNameTaken = ProblemCode{
		Code:   "room_name_taken",
		Title:  "Room name taken",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:room-name-taken",
	}
	ExportRangeTooLong = ProblemCode{
		Code:   "export_range_too_long",
		Title:  "Export range too long",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:export-range-too-long",
	}
	RoomEditStrandsBookings = ProblemCode{
		Code:   "room_edit_strands_bookings",
		Title:  "Room edit strands bookings",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:room-edit-strands-bookings",
	}
	RoomHasFutureBookings = ProblemCode{
		Code:   "room_has_future_bookings",
		Title:  "Room has future bookings",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:room-has-future-bookings",
	}
	SlotNotOnGrid = ProblemCode{
		Code:   "slot_not_on_grid",
		Title:  "Slot not on grid",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:slot-not-on-grid",
	}
	SlotStarted = ProblemCode{
		Code:   "slot_started",
		Title:  "Slot started",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:slot-started",
	}
	SlotBeyondHorizon = ProblemCode{
		Code:   "slot_beyond_horizon",
		Title:  "Slot beyond horizon",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:slot-beyond-horizon",
	}
	OutsideOpeningHours = ProblemCode{
		Code:   "outside_opening_hours",
		Title:  "Outside opening hours",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:outside-opening-hours",
	}
	AlreadyBookedThatHour = ProblemCode{
		Code:   "already_booked_that_hour",
		Title:  "Already booked that hour",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:already-booked-that-hour",
	}
	SlotFull = ProblemCode{
		Code:   "slot_full",
		Title:  "Slot full",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:slot-full",
	}
	BookingNotFound = ProblemCode{
		Code:   "booking_not_found",
		Title:  "Booking not found",
		Status: http.StatusNotFound,
		Type:   "urn:roombooking:problem:booking-not-found",
	}
	BookingCancelled = ProblemCode{
		Code:   "booking_cancelled",
		Title:  "Booking cancelled",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:booking-cancelled",
	}
	SameSlot = ProblemCode{
		Code:   "same_slot",
		Title:  "Same slot",
		Status: http.StatusUnprocessableEntity,
		Type:   "urn:roombooking:problem:same-slot",
	}
	SeatsAvailable = ProblemCode{
		Code:   "seats_available",
		Title:  "Seats available",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:seats-available",
	}
	AlreadyWaiting = ProblemCode{
		Code:   "already_waiting",
		Title:  "Already waiting",
		Status: http.StatusConflict,
		Type:   "urn:roombooking:problem:already-waiting",
	}
)

type FieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type AppError struct {
	ProblemCode ProblemCode
	Detail      string
	FieldErrors []FieldError
}

func (e *AppError) Error() string {
	return e.Detail
}

func NewAppError(code ProblemCode, detail string, fieldErrors ...FieldError) *AppError {
	return &AppError{
		ProblemCode: code,
		Detail:      detail,
		FieldErrors: fieldErrors,
	}
}

type problemDetails struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	Code      string       `json:"code"`
	RequestID string       `json:"request_id"`
	Errors    []FieldError `json:"errors"`
}

func (e *AppError) details(requestID string) problemDetails {
	return problemDetails{
		Type:      e.ProblemCode.Type,
		Title:     e.ProblemCode.Title,
		Status:    e.ProblemCode.Status,
		Detail:    e.Detail,
		Instance:  "/problems/" + requestID,
		Code:      e.ProblemCode.Code,
		RequestID: requestID,
		Errors:    fieldErrorsOrEmpty(e.FieldErrors),
	}
}

func fieldErrorsOrEmpty(fieldErrors []FieldError) []FieldError {
	if fieldErrors == nil {
		return []FieldError{}
	}
	return fieldErrors
}

func WriteProblem(w http.ResponseWriter, r *http.Request, err error) {
	requestID := requestIDFrom(r.Context())
	appError := toAppError(err, requestID)
	if appError.ProblemCode.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.Header().Set("Content-Type", problemContentType)
	w.WriteHeader(appError.ProblemCode.Status)
	if encodeErr := json.NewEncoder(w).Encode(appError.details(requestID)); encodeErr != nil {
		slog.Error("problem response not written", "request_id", requestID, "error", encodeErr)
	}
}

func toAppError(err error, requestID string) *AppError {
	var appError *AppError
	if errors.As(err, &appError) {
		return appError
	}
	var invalidInput *accounts.InvalidInputError
	if errors.As(err, &invalidInput) {
		return invalidFieldAppError(accountsFieldErrors(invalidInput))
	}
	var invalidRoom *scheduling.InvalidInputError
	if errors.As(err, &invalidRoom) {
		return invalidFieldAppError(schedulingFieldErrors(invalidRoom))
	}
	if schedulingError := schedulingAppError(err); schedulingError != nil {
		return schedulingError
	}
	if errors.Is(err, accounts.ErrEmailTaken) {
		return NewAppError(EmailTaken, "email is already registered")
	}
	if errors.Is(err, accounts.ErrInvalidCredentials) {
		return NewAppError(InvalidCredentials, "email or password is incorrect")
	}
	if errors.Is(err, accounts.ErrUnauthenticated) {
		return NewAppError(Unauthenticated, "a valid bearer token is required")
	}
	if errors.Is(err, accounts.ErrSignInLocked) {
		return NewAppError(SignInLocked, "too many failed sign ins were made, try again later")
	}
	slog.Error("unhandled error", "request_id", requestID, "error", err)
	return NewAppError(InternalError, "internal server error")
}

func schedulingAppError(err error) *AppError {
	switch {
	case errors.Is(err, scheduling.ErrForbidden):
		return NewAppError(Forbidden, "this action needs the admin account")
	case errors.Is(err, scheduling.ErrRoomNotFound):
		return NewAppError(RoomNotFound, "no room matches this id")
	case errors.Is(err, scheduling.ErrRoomNameTaken):
		return NewAppError(RoomNameTaken, "a room with this name already exists")
	case errors.Is(err, scheduling.ErrExportRangeTooLong):
		return NewAppError(ExportRangeTooLong, "an export covers at most 366 days")
	case errors.Is(err, scheduling.ErrRoomHasFutureBookings):
		return NewAppError(RoomHasFutureBookings, "the room has confirmed bookings in future slots")
	case errors.Is(err, scheduling.ErrSlotNotOnGrid):
		return NewAppError(SlotNotOnGrid, "a slot starts on a whole hour in the system time zone")
	case errors.Is(err, scheduling.ErrSlotStarted):
		return NewAppError(SlotStarted, "this slot has already started")
	case errors.Is(err, scheduling.ErrSlotBeyondHorizon):
		return NewAppError(SlotBeyondHorizon, "a slot can be booked at most 30 days ahead")
	case errors.Is(err, scheduling.ErrOutsideOpeningHours):
		return NewAppError(OutsideOpeningHours, "the room is closed at this hour")
	case errors.Is(err, scheduling.ErrAlreadyBookedThatHour):
		return NewAppError(AlreadyBookedThatHour, "you already hold a booking at this hour")
	case errors.Is(err, scheduling.ErrSlotFull):
		return NewAppError(SlotFull, "this slot has no seats left")
	case errors.Is(err, scheduling.ErrBookingNotFound):
		return NewAppError(BookingNotFound, "no booking of yours matches this id")
	case errors.Is(err, scheduling.ErrBookingCancelled):
		return NewAppError(BookingCancelled, "this booking is already cancelled")
	case errors.Is(err, scheduling.ErrSameSlot):
		return NewAppError(SameSlot, "the booking already holds this room and slot")
	case errors.Is(err, scheduling.ErrSeatsAvailable):
		return NewAppError(SeatsAvailable, "this slot still has free seats, book it instead")
	case errors.Is(err, scheduling.ErrAlreadyWaiting):
		return NewAppError(AlreadyWaiting, "you already wait for this slot in this room")
	}
	return nil
}

func strandedBookingsError(err error, location *time.Location) error {
	var stranded *scheduling.StrandedBookingsError
	if !errors.As(err, &stranded) {
		return err
	}
	earliest := stranded.Slot.Time().In(location).Format(time.RFC3339)
	return NewAppError(RoomEditStrandsBookings, "the edit would strand a future booking, the earliest slot starts at "+earliest)
}

func invalidFieldAppError(fieldErrors []FieldError) *AppError {
	return NewAppError(InvalidField, "one or more fields are invalid", fieldErrors...)
}

func accountsFieldErrors(invalidInput *accounts.InvalidInputError) []FieldError {
	fieldErrors := make([]FieldError, 0, len(invalidInput.Problems))
	for _, problem := range invalidInput.Problems {
		fieldErrors = append(fieldErrors, newFieldError(problem.Field, problem.Reason))
	}
	return fieldErrors
}

func schedulingFieldErrors(invalidInput *scheduling.InvalidInputError) []FieldError {
	fieldErrors := make([]FieldError, 0, len(invalidInput.Problems))
	for _, problem := range invalidInput.Problems {
		fieldErrors = append(fieldErrors, newFieldError(problem.Field, problem.Reason))
	}
	return fieldErrors
}

func newFieldError(field, reason string) FieldError {
	return FieldError{Field: field, Code: invalidFieldCode, Detail: reason}
}
