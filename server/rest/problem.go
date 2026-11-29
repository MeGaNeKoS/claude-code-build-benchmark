package rest

import (
	"encoding/json"
	"net/http"
)

const (
	problemContentType    = "application/problem+json"
	problemTypeAboutBlank = "about:blank"
)

type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}

func writeProblem(w http.ResponseWriter, p problem) error {
	return writeJSON(w, p.Status, problemContentType, p)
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
