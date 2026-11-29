package rest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	unknownFieldPrefix  = "json: unknown field "
	unknownFieldCode    = "unknown_field"
	jsonContentType     = "application/json"
	malformedBodyDetail = "The request body is not one JSON object."
	trailingDataDetail  = "The request body has data after the JSON object."
	unknownFieldDetail  = "This field is not accepted."
	bodyTooLargeDetail  = "The request body is larger than 16 KiB."
)

func decodeJSONBody(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return decodeFailure(err)
	}
	var trailing json.RawMessage
	err := decoder.Decode(&trailing)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if isBodyTooLarge(err) {
		return NewAppError(ProblemCodePayloadTooLarge, bodyTooLargeDetail)
	}
	return NewAppError(ProblemCodeRequestInvalid, trailingDataDetail)
}

func decodeFailure(err error) error {
	if isBodyTooLarge(err) {
		return NewAppError(ProblemCodePayloadTooLarge, bodyTooLargeDetail)
	}
	if field, found := unknownFieldName(err); found {
		return NewAppError(ProblemCodeRequestInvalid, unknownFieldDetail,
			FieldError{Field: field, Code: unknownFieldCode, Detail: unknownFieldDetail})
	}
	return NewAppError(ProblemCodeRequestInvalid, malformedBodyDetail)
}

func isBodyTooLarge(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}

func unknownFieldName(err error) (string, bool) {
	quoted, found := strings.CutPrefix(err.Error(), unknownFieldPrefix)
	if !found {
		return "", false
	}
	name, err := strconv.Unquote(quoted)
	if err != nil {
		return "", false
	}
	return name, true
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		loggerFrom(r.Context()).Error("writing JSON response failed",
			"request_id", requestIDFrom(r.Context()),
			"error", err.Error(),
		)
	}
}
