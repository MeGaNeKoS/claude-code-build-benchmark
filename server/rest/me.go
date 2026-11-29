package rest

import (
	"net/http"

	"roombooking/services/accounts"
)

func (h accountsHandler) me(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
	body := accountResponse{ID: caller.ID, Email: caller.Email, Role: caller.Role}
	if err := writeJSON(w, http.StatusOK, jsonContentType, body); err != nil {
		h.logger.ErrorContext(r.Context(), "write response failed", "error", err)
	}
}
