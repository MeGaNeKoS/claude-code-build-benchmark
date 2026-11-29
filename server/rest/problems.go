package rest

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

const (
	problemContentType     = "application/problem+json"
	problemTypePrefix      = "urn:roombooking:problem:"
	problemInstancePrefix  = "/problems/"
	challengeHeader        = "WWW-Authenticate"
	bearerChallenge        = "Bearer"
	internalErrorDetail    = "internal server error"
	payloadTooLargeDetail  = "the request body exceeds the size limit"
	routeNotFoundDetail    = "no route matches the request path"
	methodNotAllowedDetail = "the route does not accept this method"
)

type problemCode struct {
	code   string
	title  string
	status int
}

var (
	notFound         = problemCode{code: "not_found", title: "Not found", status: http.StatusNotFound}
	methodNotAllowed = problemCode{code: "method_not_allowed", title: "Method not allowed", status: http.StatusMethodNotAllowed}
	payloadTooLarge  = problemCode{code: "payload_too_large", title: "Payload too large", status: http.StatusRequestEntityTooLarge}
	notReady         = problemCode{code: "not_ready", title: "Not ready", status: http.StatusServiceUnavailable}
	internalError    = problemCode{code: "internal_error", title: "Internal error", status: http.StatusInternalServerError}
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
	code   problemCode
	detail string
	fields []fieldError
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
	return nil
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

func fieldErrorsOrEmpty(fields []fieldError) []fieldError {
	if fields == nil {
		return []fieldError{}
	}
	return fields
}

func writeJSON(w http.ResponseWriter, status int, contentType string, body any) error {
	encoded, err := json.Marshal(body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return err
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, err = w.Write(encoded)
	return err
}

func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
