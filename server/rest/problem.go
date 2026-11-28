package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

const (
	problemContentType    = "application/problem+json"
	problemTypePrefix     = "urn:roombooking:problem:"
	problemInstancePrefix = "/problems/"
	authenticateHeader    = "WWW-Authenticate"
	bearerChallenge       = "Bearer"
	internalErrorDetail   = "internal error"
)

const (
	retryAfterHeader   = "Retry-After"
	signInLockedDetail = "too many failed sign ins for this email, try again later"
	validationDetail   = "some fields are invalid"
	editStrandsDetail  = "the edit would strand booked slots"
)

var fieldProblemDetails = map[string]string{
	"invalid_email":   "email must be one bare address",
	"password_length": "password length is outside the allowed range",
	"name_length":     "name must be 1 to 100 characters",
	"capacity_range":  "capacity must be 1 to 500 seats",
	"invalid_hours":   "open must be before close, within 0 to 24",
	"invalid_hour":    "hour must be a whole number",
	"invalid_instant": "start must be a date and time with a UTC offset",
	"required":        "this field is required",
	"invalid_date":    "date must be a real day written as YYYY-MM-DD",
	"before_from":     "to must not be before from",
	"range_too_long":  "the range may span at most 366 days",
}

var sentinelProblems = []struct {
	err     error
	problem ProblemCode
	detail  string
}{
	{accounts.ErrEmailTaken, EmailTaken, "an account already uses this email"},
	{accounts.ErrInvalidCredentials, InvalidCredentials, "the email or password is wrong"},
	{accounts.ErrUnauthenticated, AuthorizationInvalid, "the token is not a live session"},
	{accounts.ErrBusy, ServiceBusy, "too many password checks are running, try again shortly"},
	{accounts.ErrStorageBusy, StorageUnavailable, "the database is busy, try again shortly"},
	{booking.ErrRoomNameTaken, RoomNameTaken, "a room already uses this name"},
	{booking.ErrRoomNotFound, RoomNotFound, "no room has this ID"},
	{booking.ErrStorageBusy, StorageUnavailable, "the database is busy, try again shortly"},
	{booking.ErrSlotNotOnHour, SlotNotOnHour, "a booking starts on the hour"},
	{booking.ErrSlotClosed, SlotClosed, "the room is not open at this hour"},
	{booking.ErrSlotStarted, SlotStarted, "the slot has already started"},
	{booking.ErrSlotTooFarAhead, SlotTooFarAhead, "bookings open at most 30 days ahead"},
	{booking.ErrAlreadyBookedThisHour, AlreadyBookedThisHour, "you already hold a booking at this hour"},
	{booking.ErrSlotFull, SlotFull, "every seat in this slot is taken"},
	{booking.ErrRoomHasFutureBookings, RoomHasFutureBookings, "the room has bookings that have not started"},
	{booking.ErrBookingNotFound, BookingNotFound, "no booking of yours has this ID"},
	{booking.ErrBookingCancelled, BookingCancelled, "the booking is already cancelled"},
	{booking.ErrRescheduleUnchanged, RescheduleUnchanged, "the move keeps the same room and start"},
	{booking.ErrSlotHasFreeSeats, SlotHasFreeSeats, "the slot has a free seat, book it directly"},
	{booking.ErrAlreadyWaiting, AlreadyWaiting, "you already wait for this slot"},
	{booking.ErrEntryNotFound, EntryNotFound, "no waiting entry of yours has this ID"},
	{booking.ErrEntryNotWaiting, EntryNotWaiting, "the waiting entry has already ended"},
}

type ProblemCode struct {
	Code   string
	Title  string
	Status int
}

var (
	InternalError    = ProblemCode{Code: "internal_error", Title: "Internal error", Status: http.StatusInternalServerError}
	NotFound         = ProblemCode{Code: "not_found", Title: "Not found", Status: http.StatusNotFound}
	MethodNotAllowed = ProblemCode{Code: "method_not_allowed", Title: "Method not allowed", Status: http.StatusMethodNotAllowed}
	PayloadTooLarge  = ProblemCode{Code: "payload_too_large", Title: "Payload too large", Status: http.StatusRequestEntityTooLarge}
	NotReady         = ProblemCode{Code: "not_ready", Title: "Not ready", Status: http.StatusServiceUnavailable}

	RequestInvalid        = ProblemCode{Code: "request_invalid", Title: "Invalid request", Status: http.StatusBadRequest}
	AuthorizationRequired = ProblemCode{Code: "authorization_required", Title: "Authorization required", Status: http.StatusUnauthorized}
	AuthorizationInvalid  = ProblemCode{Code: "authorization_invalid", Title: "Authorization invalid", Status: http.StatusUnauthorized}
	InvalidCredentials    = ProblemCode{Code: "invalid_credentials", Title: "Invalid credentials", Status: http.StatusUnauthorized}
	ValidationFailed      = ProblemCode{Code: "validation_failed", Title: "Validation failed", Status: http.StatusUnprocessableEntity}
	EmailTaken            = ProblemCode{Code: "email_taken", Title: "Email already has an account", Status: http.StatusConflict}
	SignInLocked          = ProblemCode{Code: "sign_in_locked", Title: "Sign in locked", Status: http.StatusTooManyRequests}
	ServiceBusy           = ProblemCode{Code: "service_busy", Title: "Service busy", Status: http.StatusServiceUnavailable}
	StorageUnavailable    = ProblemCode{Code: "storage_unavailable", Title: "Storage unavailable", Status: http.StatusServiceUnavailable}
	PermissionRequired    = ProblemCode{Code: "permission_required", Title: "Permission required", Status: http.StatusForbidden}
	RoomNameTaken         = ProblemCode{Code: "room_name_taken", Title: "Room name already taken", Status: http.StatusConflict}
	RoomNotFound          = ProblemCode{Code: "room_not_found", Title: "Room not found", Status: http.StatusNotFound}
	SlotNotOnHour         = ProblemCode{Code: "slot_not_on_hour", Title: "Slot not on the hour", Status: http.StatusUnprocessableEntity}
	SlotClosed            = ProblemCode{Code: "slot_closed", Title: "Slot outside opening hours", Status: http.StatusUnprocessableEntity}
	SlotStarted           = ProblemCode{Code: "slot_started", Title: "Slot has started", Status: http.StatusUnprocessableEntity}
	SlotTooFarAhead       = ProblemCode{Code: "slot_too_far_ahead", Title: "Slot too far ahead", Status: http.StatusUnprocessableEntity}
	AlreadyBookedThisHour = ProblemCode{Code: "already_booked_this_hour", Title: "Already booked this hour", Status: http.StatusConflict}
	SlotFull              = ProblemCode{Code: "slot_full", Title: "Slot full", Status: http.StatusConflict}
	EditStrandsBookings   = ProblemCode{Code: "edit_strands_bookings", Title: "Edit strands bookings", Status: http.StatusConflict}
	RoomHasFutureBookings = ProblemCode{Code: "room_has_future_bookings", Title: "Room has future bookings", Status: http.StatusConflict}
	BookingNotFound       = ProblemCode{Code: "booking_not_found", Title: "Booking not found", Status: http.StatusNotFound}
	BookingCancelled      = ProblemCode{Code: "booking_cancelled", Title: "Booking cancelled", Status: http.StatusConflict}
	RescheduleUnchanged   = ProblemCode{Code: "reschedule_unchanged", Title: "Reschedule unchanged", Status: http.StatusUnprocessableEntity}
	SlotHasFreeSeats      = ProblemCode{Code: "slot_has_free_seats", Title: "Slot has free seats", Status: http.StatusConflict}
	AlreadyWaiting        = ProblemCode{Code: "already_waiting", Title: "Already waiting", Status: http.StatusConflict}
	EntryNotFound         = ProblemCode{Code: "entry_not_found", Title: "Entry not found", Status: http.StatusNotFound}
	EntryNotWaiting       = ProblemCode{Code: "entry_not_waiting", Title: "Entry not waiting", Status: http.StatusConflict}
)

type FieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type AppError struct {
	ProblemCode   ProblemCode
	Detail        string
	FieldErrors   []FieldError
	RetryAfter    time.Duration
	StrandedSlots []string
	StrandedTotal int
}

func (e *AppError) Error() string {
	return e.Detail
}

type ProblemDetails struct {
	Type          string       `json:"type"`
	Title         string       `json:"title"`
	Status        int          `json:"status"`
	Detail        string       `json:"detail"`
	Instance      string       `json:"instance"`
	Code          string       `json:"code"`
	RequestID     string       `json:"request_id"`
	Errors        []FieldError `json:"errors"`
	StrandedSlots []string     `json:"stranded_slots,omitempty"`
	StrandedTotal int          `json:"stranded_total,omitempty"`
}

func newAppError(code ProblemCode, detail string, fieldErrors ...FieldError) *AppError {
	return &AppError{ProblemCode: code, Detail: detail, FieldErrors: fieldErrors}
}

func (e *AppError) format(requestID string) ProblemDetails {
	fieldErrors := e.FieldErrors
	if fieldErrors == nil {
		fieldErrors = []FieldError{}
	}
	return ProblemDetails{
		Type:          problemTypeURI(e.ProblemCode),
		Title:         e.ProblemCode.Title,
		Status:        e.ProblemCode.Status,
		Detail:        e.Detail,
		Instance:      problemInstancePrefix + requestID,
		Code:          e.ProblemCode.Code,
		RequestID:     requestID,
		Errors:        fieldErrors,
		StrandedSlots: e.StrandedSlots,
		StrandedTotal: e.StrandedTotal,
	}
}

func strandedSlotsAppError(err error, location *time.Location) error {
	var stranded *booking.EditStrandsBookingsError
	if !errors.As(err, &stranded) {
		return err
	}
	return &AppError{
		ProblemCode:   EditStrandsBookings,
		Detail:        editStrandsDetail,
		StrandedSlots: formatStrandedSlots(stranded.Slots, location),
		StrandedTotal: stranded.Total,
	}
}

func formatStrandedSlots(slots []time.Time, location *time.Location) []string {
	listed := slots
	if len(listed) > booking.MaxListedStrandedSlots {
		listed = listed[:booking.MaxListedStrandedSlots]
	}
	formatted := make([]string, 0, len(listed))
	for _, slot := range listed {
		formatted = append(formatted, formatInstant(slot, location))
	}
	return formatted
}

func WriteProblem(w http.ResponseWriter, requestID string, err error) {
	var appErr *AppError
	errors.As(toAppError(err), &appErr)
	if appErr.ProblemCode.Status == http.StatusUnauthorized {
		w.Header().Set(authenticateHeader, bearerChallenge)
	}
	if appErr.RetryAfter > 0 {
		w.Header().Set(retryAfterHeader, strconv.FormatInt(retryAfterSeconds(appErr.RetryAfter), 10))
	}
	w.Header().Set("Content-Type", problemContentType)
	w.WriteHeader(appErr.ProblemCode.Status)
	if encodeErr := json.NewEncoder(w).Encode(appErr.format(requestID)); encodeErr != nil {
		slog.Default().Error("writing problem body failed", "error", encodeErr)
	}
}

func toAppError(err error) error {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return err
	}
	if mapped := domainAppError(err); mapped != nil {
		return mapped
	}
	slog.Default().Error("unhandled error answered as internal error", "error", err)
	return newAppError(InternalError, internalErrorDetail)
}

func retryAfterSeconds(wait time.Duration) int64 {
	return int64((wait + time.Second - 1) / time.Second)
}

func domainAppError(err error) *AppError {
	var accountsValidation *accounts.ValidationError
	if errors.As(err, &accountsValidation) {
		return newAppError(ValidationFailed, validationDetail, accountFieldErrors(accountsValidation.Fields)...)
	}
	var roomValidation *booking.ValidationError
	if errors.As(err, &roomValidation) {
		return newAppError(ValidationFailed, validationDetail, bookingFieldErrors(roomValidation.Fields)...)
	}
	var locked *accounts.SignInLockedError
	if errors.As(err, &locked) {
		return &AppError{ProblemCode: SignInLocked, Detail: signInLockedDetail, RetryAfter: locked.RetryAfter}
	}
	for _, mapping := range sentinelProblems {
		if errors.Is(err, mapping.err) {
			return newAppError(mapping.problem, mapping.detail)
		}
	}
	return nil
}

func accountFieldErrors(problems []accounts.FieldProblem) []FieldError {
	fieldErrors := make([]FieldError, 0, len(problems))
	for _, problem := range problems {
		fieldErrors = append(fieldErrors, newFieldError(problem.Field, problem.Code))
	}
	return fieldErrors
}

func bookingFieldErrors(problems []booking.FieldProblem) []FieldError {
	fieldErrors := make([]FieldError, 0, len(problems))
	for _, problem := range problems {
		fieldErrors = append(fieldErrors, newFieldError(problem.Field, problem.Code))
	}
	return fieldErrors
}

func newFieldError(field, code string) FieldError {
	return FieldError{Field: field, Code: code, Detail: fieldProblemDetails[code]}
}

func problemTypeURI(code ProblemCode) string {
	return problemTypePrefix + strings.ReplaceAll(code.Code, "_", "-")
}
