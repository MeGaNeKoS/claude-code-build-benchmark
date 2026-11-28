package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

const (
	problemContentType    = "application/problem+json"
	problemTypePrefix     = "urn:roombooking:problem:"
	problemInstancePrefix = "/problems/"
	authenticateHeader    = "WWW-Authenticate"
	bearerChallenge       = "Bearer"
	internalErrorDetail   = "internal error"
)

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
	slog.Default().Error("unhandled error answered as internal error", "error", err)
	return newAppError(InternalError, internalErrorDetail)
}

func problemTypeURI(code ProblemCode) string {
	return problemTypePrefix + strings.ReplaceAll(code.Code, "_", "-")
}
