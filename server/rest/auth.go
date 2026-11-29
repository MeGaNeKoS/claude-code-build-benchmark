package rest

import (
	"context"
	"net/http"
	"strings"

	accountsservice "roombooking/services/accounts"
)

const bearerScheme = "Bearer"

type signedInTokenKey struct{}

func bearerToken(r *http.Request) (accountsservice.Token, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, bearerScheme) || token == "" {
		return "", false
	}
	return accountsservice.Token(token), true
}

func requireSignedIn(service *accountsservice.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, found := bearerToken(r)
		if !found {
			WriteProblem(w, r, accountsservice.ErrUnauthenticated)
			return
		}
		if _, err := service.Authenticate(r.Context(), token); err != nil {
			WriteProblem(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), signedInTokenKey{}, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func callerTokenFrom(ctx context.Context) accountsservice.Token {
	token, found := ctx.Value(signedInTokenKey{}).(accountsservice.Token)
	if !found {
		panic("request context has no signed in token: route is not wrapped in requireSignedIn")
	}
	return token
}
