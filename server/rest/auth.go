package rest

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"roombooking/services/accounts"
)

const (
	bearerScheme           = "Bearer"
	authorizationHeader    = "Authorization"
	authorizationRequired  = "sign in to continue"
	authorizationMalformed = "the Authorization header must be a Bearer token"
	permissionRequiredText = "this action needs an admin account"
)

var errCallerMissing = errors.New("admin route reached without a signed in caller on the request")

type callerContextKey struct{}

func requireCaller(service *accounts.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := bearerToken(r)
		if err != nil {
			WriteProblem(w, requestIDFrom(r.Context()), err)
			return
		}
		caller, err := service.Authenticate(r.Context(), token)
		if err != nil {
			WriteProblem(w, requestIDFrom(r.Context()), err)
			return
		}
		next.ServeHTTP(w, r.WithContext(withCaller(r.Context(), caller)))
	})
}

func adminOnly(directory *accounts.Service, next http.Handler) http.Handler {
	return requireCaller(directory, requireAdmin(next))
}

func requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, err := requestCaller(r)
		if err != nil {
			WriteProblem(w, requestIDFrom(r.Context()), err)
			return
		}
		if caller.Role != accounts.RoleAdmin {
			WriteProblem(w, requestIDFrom(r.Context()), newAppError(PermissionRequired, permissionRequiredText))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requestCaller(r *http.Request) (accounts.Caller, error) {
	caller, found := callerFrom(r.Context())
	if !found {
		return accounts.Caller{}, errCallerMissing
	}
	return caller, nil
}

func withCaller(ctx context.Context, caller accounts.Caller) context.Context {
	return context.WithValue(ctx, callerContextKey{}, caller)
}

func callerFrom(ctx context.Context) (accounts.Caller, bool) {
	caller, found := ctx.Value(callerContextKey{}).(accounts.Caller)
	return caller, found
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
