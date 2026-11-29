package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
)

const (
	sessionsPath       = "/sessions"
	currentSessionPath = "/sessions/current"
)

type signInRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

type sessionResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func handleSignIn(service *accounts.Service, location *time.Location) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request signInRequest
		if err := decodeJSON(r, &request); err != nil {
			WriteProblem(w, r, err)
			return
		}
		if request.Email == nil || request.Password == nil {
			writeMissingCredentials(w, r)
			return
		}
		session, err := service.SignIn(r.Context(), accounts.SignInInput{Email: *request.Email, Password: *request.Password})
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, sessionResponse{
			Token:     session.Token.Value(),
			ExpiresAt: session.ExpiresAt.In(location).Format(time.RFC3339),
		})
	}
}

func handleSignOut(service *accounts.Service) callerHandler {
	return func(w http.ResponseWriter, r *http.Request, caller accounts.Caller) {
		if err := service.SignOut(r.Context(), caller); err != nil {
			WriteProblem(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
