package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	accountsservice "roombooking/services/accounts"
	schedulingservice "roombooking/services/scheduling"
)

const (
	problemTypePrefix     = "urn:roombooking:problem:"
	problemInstancePrefix = "/problems/"
	problemContentType    = "application/problem+json"
	bearerChallengeHeader = "WWW-Authenticate"
	bearerChallenge       = "Bearer"
	retryAfterHeader      = "Retry-After"
	internalErrorDetail   = "An unexpected error occurred. The server log has the cause."
)

type ProblemCode struct {
	Code   string
	Title  string
	Type   string
	Status int
}

func newProblemCode(code string, title string, status int) ProblemCode {
	return ProblemCode{
		Code:   code,
		Title:  title,
		Type:   problemTypePrefix + strings.ReplaceAll(code, "_", "-"),
		Status: status,
	}
}

var (
	ProblemCodeRequestInvalid            = newProblemCode("request_invalid", "Request is invalid", http.StatusBadRequest)
	ProblemCodeNotFound                  = newProblemCode("not_found", "Not found", http.StatusNotFound)
	ProblemCodeMethodNotAllowed          = newProblemCode("method_not_allowed", "Method not allowed", http.StatusMethodNotAllowed)
	ProblemCodePayloadTooLarge           = newProblemCode("payload_too_large", "Payload too large", http.StatusRequestEntityTooLarge)
	ProblemCodeStorageUnavailable        = newProblemCode("storage_unavailable", "Storage unavailable", http.StatusServiceUnavailable)
	ProblemCodeInternalError             = newProblemCode("internal_error", "Internal error", http.StatusInternalServerError)
	ProblemCodeInvalidEmail              = newProblemCode("invalid_email", "Invalid email", http.StatusUnprocessableEntity)
	ProblemCodePasswordLength            = newProblemCode("password_length", "Password length", http.StatusUnprocessableEntity)
	ProblemCodeEmailTaken                = newProblemCode("email_taken", "Email taken", http.StatusConflict)
	ProblemCodeInvalidCredentials        = newProblemCode("invalid_credentials", "Invalid credentials", http.StatusUnauthorized)
	ProblemCodeUnauthenticated           = newProblemCode("unauthenticated", "Unauthenticated", http.StatusUnauthorized)
	ProblemCodeSignInLocked              = newProblemCode("sign_in_locked", "Sign in locked", http.StatusTooManyRequests)
	ProblemCodeAdminOnly                 = newProblemCode("admin_only", "Admin only", http.StatusForbidden)
	ProblemCodeInvalidRoomName           = newProblemCode("invalid_room_name", "Invalid room name", http.StatusUnprocessableEntity)
	ProblemCodeInvalidCapacity           = newProblemCode("invalid_capacity", "Invalid capacity", http.StatusUnprocessableEntity)
	ProblemCodeInvalidOpeningHours       = newProblemCode("invalid_opening_hours", "Invalid opening hours", http.StatusUnprocessableEntity)
	ProblemCodeRoomNameTaken             = newProblemCode("room_name_taken", "Room name taken", http.StatusConflict)
	ProblemCodeRoomNotFound              = newProblemCode("room_not_found", "Room not found", http.StatusNotFound)
	ProblemCodeInvalidSlotStart          = newProblemCode("invalid_slot_start", "Invalid slot start", http.StatusBadRequest)
	ProblemCodeSlotNotOnHour             = newProblemCode("slot_not_on_hour", "Slot not on the hour", http.StatusUnprocessableEntity)
	ProblemCodeSlotStarted               = newProblemCode("slot_started", "Slot started", http.StatusUnprocessableEntity)
	ProblemCodeSlotTooFarAhead           = newProblemCode("slot_too_far_ahead", "Slot too far ahead", http.StatusUnprocessableEntity)
	ProblemCodeOutsideOpeningHours       = newProblemCode("outside_opening_hours", "Outside opening hours", http.StatusUnprocessableEntity)
	ProblemCodeAlreadyBookedThisHour     = newProblemCode("already_booked_this_hour", "Already booked this hour", http.StatusConflict)
	ProblemCodeSlotFull                  = newProblemCode("slot_full", "Slot full", http.StatusConflict)
	ProblemCodeInvalidDate               = newProblemCode("invalid_date", "Invalid date", http.StatusBadRequest)
	ProblemCodeBookingNotFound           = newProblemCode("booking_not_found", "Booking not found", http.StatusNotFound)
	ProblemCodeBookingCancelled          = newProblemCode("booking_cancelled", "Booking cancelled", http.StatusConflict)
	ProblemCodeRescheduleSameSlot        = newProblemCode("reschedule_same_slot", "Reschedule to the same slot", http.StatusUnprocessableEntity)
	ProblemCodeSlotHasFreeSeats          = newProblemCode("slot_has_free_seats", "Slot has free seats", http.StatusConflict)
	ProblemCodeAlreadyWaiting            = newProblemCode("already_waiting", "Already waiting", http.StatusConflict)
	ProblemCodeRoomChangeStrandsBookings = newProblemCode("room_change_strands_bookings", "Room change strands bookings", http.StatusConflict)
	ProblemCodeRoomHasFutureBookings     = newProblemCode("room_has_future_bookings", "Room has future bookings", http.StatusConflict)
	ProblemCodeInvalidDateRange          = newProblemCode("invalid_date_range", "Invalid date range", http.StatusUnprocessableEntity)
)

type FieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type AppError struct {
	ProblemCode        ProblemCode
	Detail             string
	FieldErrors        []FieldError
	RetryAfter         time.Duration
	AffectedSlotStarts []string
}

func (e *AppError) Error() string {
	return e.ProblemCode.Code + ": " + e.Detail
}

func NewAppError(code ProblemCode, detail string, fieldErrors ...FieldError) *AppError {
	return &AppError{ProblemCode: code, Detail: detail, FieldErrors: fieldErrors}
}

type problemBody struct {
	Type               string       `json:"type"`
	Title              string       `json:"title"`
	Status             int          `json:"status"`
	Detail             string       `json:"detail"`
	Instance           string       `json:"instance"`
	Code               string       `json:"code"`
	RequestID          string       `json:"request_id"`
	Errors             []FieldError `json:"errors"`
	AffectedSlotStarts []string     `json:"affected_slot_starts,omitempty"`
}

func WriteProblem(w http.ResponseWriter, r *http.Request, err error) {
	requestID := requestIDFrom(r.Context())
	appErr := appErrorFor(r, err)
	fieldErrors := appErr.FieldErrors
	if fieldErrors == nil {
		fieldErrors = []FieldError{}
	}
	code := appErr.ProblemCode
	body := problemBody{
		Type:               code.Type,
		Title:              code.Title,
		Status:             code.Status,
		Detail:             appErr.Detail,
		Instance:           problemInstancePrefix + requestID,
		Code:               code.Code,
		RequestID:          requestID,
		Errors:             fieldErrors,
		AffectedSlotStarts: appErr.AffectedSlotStarts,
	}
	w.Header().Set("Content-Type", problemContentType)
	if code.Status == http.StatusUnauthorized {
		w.Header().Set(bearerChallengeHeader, bearerChallenge)
	}
	if appErr.RetryAfter > 0 {
		w.Header().Set(retryAfterHeader, strconv.FormatInt(retryAfterSeconds(appErr.RetryAfter), 10))
	}
	w.WriteHeader(code.Status)
	if encodeErr := json.NewEncoder(w).Encode(body); encodeErr != nil {
		loggerFrom(r.Context()).Error("writing problem body failed", "request_id", requestID, "error", encodeErr.Error())
	}
}

func formatSlotStarts(slots []time.Time) []string {
	formatted := make([]string, 0, len(slots))
	for _, slot := range slots {
		formatted = append(formatted, slot.Format(time.RFC3339))
	}
	return formatted
}

func retryAfterSeconds(wait time.Duration) int64 {
	return int64((wait + time.Second - 1) / time.Second)
}

func appErrorFor(r *http.Request, err error) *AppError {
	var appErr *AppError
	if errors.As(toAppError(err), &appErr) {
		return appErr
	}
	loggerFrom(r.Context()).Error("request failed with an error that is not an application error",
		"request_id", requestIDFrom(r.Context()),
		"error", err.Error(),
	)
	return NewAppError(ProblemCodeInternalError, internalErrorDetail)
}

func toAppError(err error) error {
	var locked *accountsservice.SignInLockedError
	if errors.As(err, &locked) {
		appErr := NewAppError(ProblemCodeSignInLocked, "Too many failed sign ins for this email. Wait before trying again.")
		appErr.RetryAfter = locked.RetryAfter
		return appErr
	}
	var stranded *schedulingservice.RoomChangeStrandsBookingsError
	if errors.As(err, &stranded) {
		appErr := NewAppError(ProblemCodeRoomChangeStrandsBookings, "The change would strand bookings in the listed slots.")
		appErr.AffectedSlotStarts = formatSlotStarts(stranded.SlotStarts)
		return appErr
	}
	var badHours *schedulingservice.InvalidOpeningHoursError
	if errors.As(err, &badHours) {
		return NewAppError(ProblemCodeInvalidOpeningHours,
			fmt.Sprintf("The opening hours for %s are not valid: %s.", badHours.Weekday, badHours.Reason))
	}
	switch {
	case errors.Is(err, schedulingservice.ErrInvalidRoomName):
		return NewAppError(ProblemCodeInvalidRoomName, "The room name must be 1 to 100 characters after trimming spaces.")
	case errors.Is(err, schedulingservice.ErrInvalidCapacity):
		return NewAppError(ProblemCodeInvalidCapacity, "The capacity must be from 1 to 1000.")
	case errors.Is(err, schedulingservice.ErrRoomNameTaken):
		return NewAppError(ProblemCodeRoomNameTaken, "An active room already has this name.")
	case errors.Is(err, schedulingservice.ErrRoomNotFound):
		return NewAppError(ProblemCodeRoomNotFound, "No active room has this id.")
	case errors.Is(err, schedulingservice.ErrRoomHasFutureBookings):
		return NewAppError(ProblemCodeRoomHasFutureBookings, "The room has confirmed bookings in slots not started. Cancel them before deleting the room.")
	case errors.Is(err, schedulingservice.ErrInvalidDateRange):
		return NewAppError(ProblemCodeInvalidDateRange, "from must not be after to, and the range can be at most 366 days.")
	case errors.Is(err, schedulingservice.ErrSlotNotOnHour):
		return NewAppError(ProblemCodeSlotNotOnHour, "The slot start must be a whole hour written with the system zone's offset.")
	case errors.Is(err, schedulingservice.ErrSlotStarted):
		return NewAppError(ProblemCodeSlotStarted, "This slot has already started.")
	case errors.Is(err, schedulingservice.ErrSlotTooFarAhead):
		return NewAppError(ProblemCodeSlotTooFarAhead, "Slots can be booked at most 30 days ahead.")
	case errors.Is(err, schedulingservice.ErrOutsideOpeningHours):
		return NewAppError(ProblemCodeOutsideOpeningHours, "The room is not open for this slot.")
	case errors.Is(err, schedulingservice.ErrAlreadyBookedThisHour):
		return NewAppError(ProblemCodeAlreadyBookedThisHour, "You already hold a booking at this hour.")
	case errors.Is(err, schedulingservice.ErrSlotFull):
		return NewAppError(ProblemCodeSlotFull, "This slot is full. Its waitlist is open.")
	case errors.Is(err, schedulingservice.ErrBookingNotFound):
		return NewAppError(ProblemCodeBookingNotFound, "No booking of yours has this id.")
	case errors.Is(err, schedulingservice.ErrBookingCancelled):
		return NewAppError(ProblemCodeBookingCancelled, "This booking is already cancelled.")
	case errors.Is(err, schedulingservice.ErrRescheduleSameSlot):
		return NewAppError(ProblemCodeRescheduleSameSlot, "The booking already holds this room and slot.")
	case errors.Is(err, schedulingservice.ErrSlotHasFreeSeats):
		return NewAppError(ProblemCodeSlotHasFreeSeats, "This slot has free seats. Book one instead of waiting.")
	case errors.Is(err, schedulingservice.ErrAlreadyWaiting):
		return NewAppError(ProblemCodeAlreadyWaiting, "You already wait for this room at this slot.")
	case errors.Is(err, accountsservice.ErrInvalidEmail):
		return NewAppError(ProblemCodeInvalidEmail, "The email is not a plain address.")
	case errors.Is(err, accountsservice.ErrPasswordLength):
		return NewAppError(ProblemCodePasswordLength, "The password must be 12 to 128 characters.")
	case errors.Is(err, accountsservice.ErrEmailTaken):
		return NewAppError(ProblemCodeEmailTaken, "An account with this email already exists.")
	case errors.Is(err, accountsservice.ErrInvalidCredentials):
		return NewAppError(ProblemCodeInvalidCredentials, "The email or password is not correct.")
	case errors.Is(err, accountsservice.ErrUnauthenticated):
		return NewAppError(ProblemCodeUnauthenticated, "Sign in to use this route.")
	}
	return err
}
