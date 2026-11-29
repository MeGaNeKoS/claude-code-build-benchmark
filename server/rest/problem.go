package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	accountsservice "roombooking/services/accounts"
)

const (
	problemTypePrefix     = "urn:roombooking:problem:"
	problemInstancePrefix = "/problems/"
	problemContentType    = "application/problem+json"
	bearerChallengeHeader = "WWW-Authenticate"
	bearerChallenge       = "Bearer"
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
	ProblemCodeRequestInvalid     = newProblemCode("request_invalid", "Request is invalid", http.StatusBadRequest)
	ProblemCodeNotFound           = newProblemCode("not_found", "Not found", http.StatusNotFound)
	ProblemCodeMethodNotAllowed   = newProblemCode("method_not_allowed", "Method not allowed", http.StatusMethodNotAllowed)
	ProblemCodePayloadTooLarge    = newProblemCode("payload_too_large", "Payload too large", http.StatusRequestEntityTooLarge)
	ProblemCodeStorageUnavailable = newProblemCode("storage_unavailable", "Storage unavailable", http.StatusServiceUnavailable)
	ProblemCodeInternalError      = newProblemCode("internal_error", "Internal error", http.StatusInternalServerError)
	ProblemCodeInvalidEmail       = newProblemCode("invalid_email", "Invalid email", http.StatusUnprocessableEntity)
	ProblemCodePasswordLength     = newProblemCode("password_length", "Password length", http.StatusUnprocessableEntity)
	ProblemCodeEmailTaken         = newProblemCode("email_taken", "Email taken", http.StatusConflict)
	ProblemCodeInvalidCredentials = newProblemCode("invalid_credentials", "Invalid credentials", http.StatusUnauthorized)
	ProblemCodeUnauthenticated    = newProblemCode("unauthenticated", "Unauthenticated", http.StatusUnauthorized)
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
	return e.ProblemCode.Code + ": " + e.Detail
}

func NewAppError(code ProblemCode, detail string, fieldErrors ...FieldError) *AppError {
	return &AppError{ProblemCode: code, Detail: detail, FieldErrors: fieldErrors}
}

type problemBody struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	Code      string       `json:"code"`
	RequestID string       `json:"request_id"`
	Errors    []FieldError `json:"errors"`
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
		Type:      code.Type,
		Title:     code.Title,
		Status:    code.Status,
		Detail:    appErr.Detail,
		Instance:  problemInstancePrefix + requestID,
		Code:      code.Code,
		RequestID: requestID,
		Errors:    fieldErrors,
	}
	w.Header().Set("Content-Type", problemContentType)
	if code.Status == http.StatusUnauthorized {
		w.Header().Set(bearerChallengeHeader, bearerChallenge)
	}
	w.WriteHeader(code.Status)
	if encodeErr := json.NewEncoder(w).Encode(body); encodeErr != nil {
		loggerFrom(r.Context()).Error("writing problem body failed", "request_id", requestID, "error", encodeErr.Error())
	}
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
	switch {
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
