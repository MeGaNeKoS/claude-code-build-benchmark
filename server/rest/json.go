package rest

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

const jsonContentType = "application/json"

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return bodyError(err)
	}
	trailing := decoder.Decode(&struct{}{})
	if errors.Is(trailing, io.EOF) {
		return nil
	}
	return bodyError(trailing)
}

func bodyError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return NewAppError(RequestTooLarge, "request body is over 64 KiB")
	}
	return NewAppError(InvalidRequest, "request body must be one JSON object with known fields")
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("json response not written", "request_id", requestIDFrom(r.Context()), "error", err)
	}
}
