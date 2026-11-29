package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

const problemContentType = "application/problem+json"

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
	slog.Error("unhandled error", "request_id", requestID, "error", err)
	return NewAppError(InternalError, "internal server error")
}
