package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type problemCategory struct {
	code   string
	title  string
	status int
}

var (
	waitlistAlreadyJoined     = problemCategory{"waitlist_already_joined", "Waitlist already joined", http.StatusConflict}
	slotHasSpace              = problemCategory{"slot_has_space", "Slot has space", http.StatusConflict}
	requestInvalid            = problemCategory{"request_invalid", "Invalid request", http.StatusBadRequest}
	invalidCredentials        = problemCategory{"invalid_credentials", "Invalid credentials", http.StatusUnauthorized}
	authorizationRequired     = problemCategory{"authorization_required", "Authorization required", http.StatusUnauthorized}
	authorizationInvalid      = problemCategory{"authorization_invalid", "Invalid authorization", http.StatusUnauthorized}
	permissionRequired        = problemCategory{"permission_required", "Permission required", http.StatusForbidden}
	notFound                  = problemCategory{"not_found", "Resource not found", http.StatusNotFound}
	methodNotAllowed          = problemCategory{"method_not_allowed", "Method not allowed", http.StatusMethodNotAllowed}
	requestTooLarge           = problemCategory{"request_too_large", "Request too large", http.StatusRequestEntityTooLarge}
	emailInUse                = problemCategory{"email_in_use", "Email in use", http.StatusConflict}
	roomNameInUse             = problemCategory{"room_name_in_use", "Room name in use", http.StatusConflict}
	slotUnavailable           = problemCategory{"slot_unavailable", "Slot unavailable", http.StatusConflict}
	slotFull                  = problemCategory{"slot_full", "Slot full", http.StatusConflict}
	bookingOverlap            = problemCategory{"booking_overlap", "Booking overlap", http.StatusConflict}
	bookingStarted            = problemCategory{"booking_started", "Booking started", http.StatusConflict}
	bookingAlreadyCancelled   = problemCategory{"booking_already_cancelled", "Booking already cancelled", http.StatusConflict}
	bookingUnchanged          = problemCategory{"booking_unchanged", "Booking unchanged", http.StatusConflict}
	roomHasFutureBookings     = problemCategory{"room_has_future_bookings", "Room has future bookings", http.StatusConflict}
	roomChangeStrandsBookings = problemCategory{"room_change_strands_bookings", "Room change strands bookings", http.StatusConflict}
	rateLimited               = problemCategory{"rate_limited", "Sign in limit reached", http.StatusTooManyRequests}
	storageUnavailable        = problemCategory{"storage_unavailable", "Storage unavailable", http.StatusServiceUnavailable}
	internalError             = problemCategory{"internal_error", "Internal error", http.StatusInternalServerError}
	notReady                  = problemCategory{"not_ready", "Service not ready", http.StatusServiceUnavailable}
)

type fieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type problem struct {
	category          problemCategory
	detail            string
	fields            []fieldError
	retryAfterSeconds int64
	conflict          *roomConflictBody
}

func (p *problem) Error() string {
	return p.detail
}

type problemDetails struct {
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Status    int               `json:"status"`
	Detail    string            `json:"detail"`
	Instance  string            `json:"instance"`
	Code      string            `json:"code"`
	RequestID string            `json:"request_id"`
	Errors    []fieldError      `json:"errors"`
	Conflict  *roomConflictBody `json:"conflict,omitempty"`
}

func (s *Server) writeProblem(w *response, r *http.Request, err error) {
	var failure *problem
	if !errors.As(err, &failure) {
		s.log.ErrorContext(r.Context(), "request failed", "request_id", w.requestID, "cause_type", fmt.Sprintf("%T", err))
		failure = &problem{category: internalError, detail: "Refer to the request ID when reporting this failure."}
	}
	category := failure.category
	if category.status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if failure.retryAfterSeconds > 0 {
		w.Header().Set("Retry-After", strconv.FormatInt(failure.retryAfterSeconds, 10))
	}
	fields := failure.fields
	if fields == nil {
		fields = []fieldError{}
	}
	body := problemDetails{
		Type:  "urn:room-booking:problem:" + strings.ReplaceAll(category.code, "_", "-"),
		Title: category.title, Status: category.status, Detail: failure.detail,
		Instance: "/problems/" + w.requestID, Code: category.code, RequestID: w.requestID, Errors: fields, Conflict: failure.conflict,
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(category.status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		panic(http.ErrAbortHandler)
	}
}
