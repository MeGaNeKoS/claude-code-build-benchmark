package rest

import (
	"net/http"

	"roombooking/services/accounts"
)

type sessionResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func (h accountsHandler) signIn(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(r, &request); err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	session, err := h.service.SignIn(r.Context(), request.Email, request.Password)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	body := sessionResponse{Token: session.Token, ExpiresAt: formatInstant(session.ExpiresAt, h.location)}
	if err := writeJSON(w, http.StatusCreated, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}

func (h accountsHandler) signOut(w http.ResponseWriter, r *http.Request, _ accounts.Caller) {
	token, err := bearerToken(r)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	if err := h.service.SignOut(r.Context(), token); err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
