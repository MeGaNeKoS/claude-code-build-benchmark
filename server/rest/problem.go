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
)

var fieldProblemDetails = map[string]string{
	"invalid_email":   "email must be one bare address",
	"password_length": "password length is outside the allowed range",
}

var accountsProblems = []struct {
	err     error
	problem ProblemCode
	detail  string
}{
	{accounts.ErrEmailTaken, EmailTaken, "an account already uses this email"},
	{accounts.ErrInvalidCredentials, InvalidCredentials, "the email or password is wrong"},
	{accounts.ErrUnauthenticated, AuthorizationInvalid, "the token is not a live session"},
	{accounts.ErrBusy, ServiceBusy, "too many password checks are running, try again shortly"},
	{accounts.ErrStorageBusy, StorageUnavailable, "the database is busy, try again shortly"},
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
	RetryAfter  time.Duration
}

func (e *AppError) Error() string {
	return e.Detail
}

type ProblemDetails struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	Code      string       `json:"code"`
	RequestID string       `json:"request_id"`
	Errors    []FieldError `json:"errors"`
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
		Type:      problemTypeURI(e.ProblemCode),
		Title:     e.ProblemCode.Title,
		Status:    e.ProblemCode.Status,
		Detail:    e.Detail,
		Instance:  problemInstancePrefix + requestID,
		Code:      e.ProblemCode.Code,
		RequestID: requestID,
		Errors:    fieldErrors,
	}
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
	if mapped := accountsAppError(err); mapped != nil {
		return mapped
	}
	slog.Default().Error("unhandled error answered as internal error", "error", err)
	return newAppError(InternalError, internalErrorDetail)
}

func retryAfterSeconds(wait time.Duration) int64 {
	return int64((wait + time.Second - 1) / time.Second)
}

func accountsAppError(err error) *AppError {
	var validation *accounts.ValidationError
	if errors.As(err, &validation) {
		return validationAppError(validation)
	}
	var locked *accounts.SignInLockedError
	if errors.As(err, &locked) {
		return &AppError{ProblemCode: SignInLocked, Detail: signInLockedDetail, RetryAfter: locked.RetryAfter}
	}
	for _, mapping := range accountsProblems {
		if errors.Is(err, mapping.err) {
			return newAppError(mapping.problem, mapping.detail)
		}
	}
	return nil
}

func validationAppError(validation *accounts.ValidationError) *AppError {
	fieldErrors := make([]FieldError, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		fieldErrors = append(fieldErrors, FieldError{Field: field.Field, Code: field.Code, Detail: fieldProblemDetails[field.Code]})
	}
	return newAppError(ValidationFailed, validationDetail, fieldErrors...)
}

func problemTypeURI(code ProblemCode) string {
	return problemTypePrefix + strings.ReplaceAll(code.Code, "_", "-")
}
