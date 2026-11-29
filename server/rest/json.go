package rest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const requestBodyWhitespace = " \t\r\n"

func decodeJSON(r *http.Request, dst any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return err
		}
		return requestInvalidProblem()
	}
	if !isJSONObject(body) {
		return requestInvalidProblem()
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return requestInvalidProblem()
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return requestInvalidProblem()
	}
	return nil
}

func isJSONObject(body []byte) bool {
	trimmed := bytes.TrimLeft(body, requestBodyWhitespace)
	return len(trimmed) > 0 && trimmed[0] == '{'
}

func requestInvalidProblem() *problemError {
	return newProblem(requestInvalid, requestInvalidDetail)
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
