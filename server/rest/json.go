package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

const (
	jsonContentType      = "application/json"
	requestInvalidDetail = "request body must be one JSON object with the expected fields"
)

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return invalidBodyError(err)
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		return invalidBodyError(err)
	}
	return nil
}

func invalidBodyError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return newAppError(PayloadTooLarge, bodyTooLargeDetail)
	}
	return newAppError(RequestInvalid, requestInvalidDetail)
}

func writeJSON(w http.ResponseWriter, status int, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	_, err = w.Write(body)
	return err
}

func formatInstant(t time.Time, location *time.Location) string {
	return t.In(location).Format(time.RFC3339)
}
