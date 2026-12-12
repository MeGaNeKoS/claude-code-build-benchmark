package rest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"
)

const maxBody = 64 << 10

type fieldError struct {
	Field  string `json:"field"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type failure struct {
	status       int
	code, detail string
	fields       []fieldError
}

func (f *failure) Error() string { return f.detail }

func refusal(status int, code, detail string) *failure {
	return &failure{status: status, code: code, detail: detail, fields: []fieldError{}}
}

func invalid(field, code, detail string) *failure {
	f := refusal(400, code, detail)
	f.fields = append(f.fields, fieldError{field, code, detail})
	return f
}

func unavailable() *failure {
	return refusal(503, "storage_unavailable", "Storage is unavailable. Try again shortly.")
}
func tooLarge() *failure {
	return refusal(413, "request_too_large", "The request body exceeds 64 KiB.")
}
func panicType(value any) string { return fmt.Sprintf("%T", value) }

func problem(w http.ResponseWriter, err error) {
	if response, ok := w.(*response); ok && response.status != 0 {
		panic(http.ErrAbortHandler)
	}
	id := w.Header().Get("X-Request-ID")
	f, ok := errors.AsType[*failure](err)
	if !ok {
		slog.Error("request failed", "request_id", id, "error_type", panicType(err))
		f = unavailable()
	}
	if f.status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.Header().Set("Content-Type", "application/problem+json")
	body := map[string]any{
		"type":  "urn:room-booking:problem:" + strings.ReplaceAll(f.code, "_", "-"),
		"title": http.StatusText(f.status), "status": f.status, "detail": f.detail, "instance": "/problems/" + id,
		"code": f.code, "request_id": id, "errors": f.fields,
	}
	w.WriteHeader(f.status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		panic(http.ErrAbortHandler)
	}
}

func send(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}

func decode(r *http.Request, target any) error {
	raw, err := io.ReadAll(r.Body)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return tooLarge()
	}
	raw = bytes.TrimSpace(raw)
	malformed := refusal(400, "request_invalid", "Send one JSON object containing only supported fields and values.")
	if err != nil || len(raw) == 0 || raw[0] != '{' || !utf8.Valid(raw) || !json.Valid(raw) {
		return malformed
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return malformed
	}
	return nil
}
