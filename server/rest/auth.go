package rest

import (
	"net/http"
	"strings"

	"roombooking/services/accounts"
)

const (
	bearerScheme           = "Bearer"
	authorizationHeader    = "Authorization"
	authorizationRequired  = "sign in to continue"
	authorizationMalformed = "the Authorization header must be a Bearer token"
)

func requireCaller(service *accounts.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := bearerToken(r)
		if err != nil {
			WriteProblem(w, requestIDFrom(r.Context()), err)
			return
		}
		if _, err := service.Authenticate(r.Context(), token); err != nil {
			WriteProblem(w, requestIDFrom(r.Context()), err)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func bearerToken(r *http.Request) (accounts.Token, error) {
	header := r.Header.Get(authorizationHeader)
	if header == "" {
		return "", newAppError(AuthorizationRequired, authorizationRequired)
	}
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, bearerScheme) || token == "" {
		return "", newAppError(AuthorizationInvalid, authorizationMalformed)
	}
	return accounts.Token(token), nil
}
