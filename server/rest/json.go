package rest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		closeUnreadBody(w, r)
		return &problem{category: requestInvalid, detail: "Send an application/json request body."}
	}
	body, err := io.ReadAll(r.Body)
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return &problem{category: requestTooLarge, detail: "Send a smaller JSON body."}
	}
	if err != nil || !utf8.Valid(body) {
		return &problem{category: requestInvalid, detail: "Send one valid UTF-8 JSON object."}
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return &problem{category: requestInvalid, detail: "Send one JSON object using the supported fields."}
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return &problem{category: requestInvalid, detail: "Send exactly one JSON object."}
	}
	return nil
}
