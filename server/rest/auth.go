package rest

import (
	"net/http"
	"strings"

	"roombooking/services/accounts"
)

const (
	bearerScheme = "Bearer"
	bearerSep    = " "
)

func bearerToken(r *http.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", newProblem(authorizationRequired, authorizationRequiredDetail)
	}
	scheme, token, found := strings.Cut(header, bearerSep)
	if !found || !strings.EqualFold(scheme, bearerScheme) || token == "" || strings.Contains(token, bearerSep) {
		return "", newProblem(authorizationInvalid, authorizationInvalidDetail)
	}
	return token, nil
}

func (h accountsHandler) signedIn(next func(w http.ResponseWriter, r *http.Request, caller accounts.Caller)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := bearerToken(r)
		if err != nil {
			writeProblem(w, r, h.logger, err)
			return
		}
		caller, err := h.service.Authenticate(r.Context(), token)
		if err != nil {
			writeProblem(w, r, h.logger, err)
			return
		}
		next(w, r, caller)
	}
}
