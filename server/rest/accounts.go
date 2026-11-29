package rest

import (
	"log/slog"
	"net/http"
	"time"

	"roombooking/services/accounts"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type accountResponse struct {
	ID    accounts.UserID `json:"id"`
	Email accounts.Email  `json:"email"`
	Role  accounts.Role   `json:"role"`
}

type accountsHandler struct {
	service  *accounts.Service
	logger   *slog.Logger
	location *time.Location
}

func (h accountsHandler) signUp(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if err := decodeJSON(r, &request); err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	account, err := h.service.SignUp(r.Context(), request.Email, request.Password)
	if err != nil {
		writeProblem(w, r, h.logger, err)
		return
	}
	body := accountResponse{ID: account.ID, Email: account.Email, Role: account.Role}
	if err := writeJSON(w, http.StatusCreated, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}
