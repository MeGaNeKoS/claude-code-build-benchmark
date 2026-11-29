package rest

import (
	"net/http"
	"strings"

	"roombooking/services/accounts"
)

const bearerScheme = "Bearer"

type callerHandler func(w http.ResponseWriter, r *http.Request, caller accounts.Caller)

func authenticated(service *accounts.Service, handler callerHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			WriteProblem(w, r, accounts.ErrUnauthenticated)
			return
		}
		caller, err := service.Authenticate(r.Context(), token)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		handler(w, r, caller)
	}
}

func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, bearerScheme) {
		return "", false
	}
	return token, true
}
