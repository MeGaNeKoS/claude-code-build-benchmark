package rest

import (
	"context"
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
	problemContentType     = "application/problem+json"
	problemTypePrefix      = "urn:roombooking:problem:"
	problemInstancePrefix  = "/problems/"
	challengeHeader        = "WWW-Authenticate"
	bearerChallenge        = "Bearer"
	retryAfterHeader       = "Retry-After"
	internalErrorDetail    = "internal server error"
	payloadTooLargeDetail  = "the request body exceeds the size limit"
	routeNotFoundDetail    = "no route matches the request path"
	methodNotAllowedDetail = "the route does not accept this method"
	requestInvalidDetail   = "the request body is not one JSON object with known fields"
	validationFailedDetail = "one or more fields break a rule"
	emailTakenDetail       = "the email is already registered"
	invalidFieldCode       = "invalid"

	signInRefusedDetail         = "the email or password is wrong"
	authorizationRequiredDetail = "the request needs a bearer token"
	authorizationInvalidDetail  = "the bearer token is unknown, expired, or signed out"
	tooManyAttemptsDetail       = "too many failed sign ins for this email, retry later"
	adminOnlyDetail             = "only an admin may do this"
	roomNotFoundDetail          = "no live room has this id"
	roomNameTakenDetail         = "a live room already has this name"
)

type problemCode struct {
	code   string
	title  string
	status int
}

var (
	notFound              = problemCode{code: "not_found", title: "Not found", status: http.StatusNotFound}
	methodNotAllowed      = problemCode{code: "method_not_allowed", title: "Method not allowed", status: http.StatusMethodNotAllowed}
	payloadTooLarge       = problemCode{code: "payload_too_large", title: "Payload too large", status: http.StatusRequestEntityTooLarge}
	notReady              = problemCode{code: "not_ready", title: "Not ready", status: http.StatusServiceUnavailable}
	internalError         = problemCode{code: "internal_error", title: "Internal error", status: http.StatusInternalServerError}
	requestInvalid        = problemCode{code: "request_invalid", title: "Request invalid", status: http.StatusBadRequest}
	validationFailed      = problemCode{code: "validation_failed", title: "Validation failed", status: http.StatusUnprocessableEntity}
	emailTaken            = problemCode{code: "email_taken", title: "Email taken", status: http.StatusConflict}
	invalidCredentials    = problemCode{code: "invalid_credentials", title: "Invalid credentials", status: http.StatusUnauthorized}
	authorizationRequired = problemCode{code: "authorization_required", title: "Authorization required", status: http.StatusUnauthorized}
	authorizationInvalid  = problemCode{code: "authorization_invalid", title: "Authorization invalid", status: http.StatusUnauthorized}
	tooManyAttempts       = problemCode{code: "too_many_attempts", title: "Too many attempts", status: http.StatusTooManyRequests}
	adminOnly             = problemCode{code: "admin_only", title: "Admin only", status: http.StatusForbidden}
	roomNotFound          = problemCode{code: "room_not_found", title: "Room not found", status: http.StatusNotFound}
	roomNameTaken         = problemCode{code: "room_name_taken", title: "Room name taken", status: http.StatusConflict}
)

func (c problemCode) typeURI() string {
	return problemTypePrefix + strings.ReplaceAll(c.code, "_", "-")
}

type fieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type problemError struct {
	code       problemCode
	detail     string
	fields     []fieldError
	retryAfter time.Duration
}

func (e *problemError) Error() string {
	return e.detail
}

func newProblem(code problemCode, detail string, fields ...fieldError) *problemError {
	return &problemError{code: code, detail: detail, fields: fields}
}

type problemBody struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	Code      string       `json:"code"`
	RequestID string       `json:"request_id"`
	Errors    []fieldError `json:"errors"`
}

func toProblem(err error) *problemError {
	var problem *problemError
	if errors.As(err, &problem) {
		return problem
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return payloadTooLargeProblem()
	}
	var validation *accounts.ValidationError
	if errors.As(err, &validation) {
		return newProblem(validationFailed, validationFailedDetail, fieldErrorsFrom(validation.Fields)...)
	}
	if errors.Is(err, accounts.ErrEmailTaken) {
		return newProblem(emailTaken, emailTakenDetail)
	}
	if errors.Is(err, accounts.ErrInvalidCredentials) {
		return newProblem(invalidCredentials, signInRefusedDetail)
	}
	if errors.Is(err, accounts.ErrUnauthenticated) {
		return newProblem(authorizationInvalid, authorizationInvalidDetail)
	}
	var refused *accounts.TooManyAttemptsError
	if errors.As(err, &refused) {
		problem := newProblem(tooManyAttempts, tooManyAttemptsDetail)
		problem.retryAfter = refused.RetryAfter
		return problem
	}
	var bookingValidation *booking.ValidationError
	if errors.As(err, &bookingValidation) {
		return newProblem(validationFailed, validationFailedDetail, bookingFieldErrorsFrom(bookingValidation.Fields)...)
	}
	if errors.Is(err, booking.ErrAdminOnly) {
		return newProblem(adminOnly, adminOnlyDetail)
	}
	if errors.Is(err, booking.ErrRoomNotFound) {
		return newProblem(roomNotFound, roomNotFoundDetail)
	}
	if errors.Is(err, booking.ErrRoomNameTaken) {
		return newProblem(roomNameTaken, roomNameTakenDetail)
	}
	return nil
}

func fieldErrorsFrom(fields []accounts.FieldError) []fieldError {
	converted := make([]fieldError, 0, len(fields))
	for _, field := range fields {
		converted = append(converted, fieldError{Field: field.Field, Code: invalidFieldCode, Detail: field.Reason})
	}
	return converted
}

func bookingFieldErrorsFrom(fields []booking.FieldError) []fieldError {
	converted := make([]fieldError, 0, len(fields))
	for _, field := range fields {
		converted = append(converted, fieldError{Field: field.Field, Code: invalidFieldCode, Detail: field.Reason})
	}
	return converted
}

func payloadTooLargeProblem() *problemError {
	return newProblem(payloadTooLarge, payloadTooLargeDetail)
}

func writeProblem(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	requestID := requestIDFrom(r.Context())
	problem := toProblem(err)
	if problem == nil {
		logger.ErrorContext(r.Context(), "unhandled error", "request_id", requestID, "error", err)
		problem = newProblem(internalError, internalErrorDetail)
	}
	if problem.code.status == http.StatusUnauthorized {
		w.Header().Set(challengeHeader, bearerChallenge)
	}
	if problem.retryAfter > 0 {
		w.Header().Set(retryAfterHeader, strconv.FormatInt(wholeSecondsCeiling(problem.retryAfter), 10))
	}
	body := problemBody{
		Type:      problem.code.typeURI(),
		Title:     problem.code.title,
		Status:    problem.code.status,
		Detail:    problem.detail,
		Instance:  problemInstancePrefix + requestID,
		Code:      problem.code.code,
		RequestID: requestID,
		Errors:    fieldErrorsOrEmpty(problem.fields),
	}
	if writeErr := writeJSON(w, problem.code.status, problemContentType, body); writeErr != nil {
		logger.ErrorContext(r.Context(), "problem response not written", "request_id", requestID, "error", writeErr)
	}
}

func wholeSecondsCeiling(duration time.Duration) int64 {
	return int64((duration + time.Second - 1) / time.Second)
}

func fieldErrorsOrEmpty(fields []fieldError) []fieldError {
	if fields == nil {
		return []fieldError{}
	}
	return fields
}

func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
