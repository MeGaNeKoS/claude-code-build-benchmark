package rest

import (
	"context"
	"net/http"
	"strings"

	accountsservice "roombooking/services/accounts"
)

const bearerScheme = "Bearer"

type callerKey struct{}

type caller struct {
	account accountsservice.Account
	token   accountsservice.Token
}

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
		account, err := service.Authenticate(r.Context(), token)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), callerKey{}, caller{account: account, token: token})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if callerFrom(r.Context()).Role != accountsservice.RoleAdmin {
			WriteProblem(w, r, NewAppError(ProblemCodeAdminOnly, "Only an admin can do this."))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func callerFrom(ctx context.Context) accountsservice.Account {
	return callerOf(ctx).account
}

func callerTokenFrom(ctx context.Context) accountsservice.Token {
	return callerOf(ctx).token
}

func callerOf(ctx context.Context) caller {
	current, found := ctx.Value(callerKey{}).(caller)
	if !found {
		panic("request context has no signed in caller: route is not wrapped in requireSignedIn")
	}
	return current
}
