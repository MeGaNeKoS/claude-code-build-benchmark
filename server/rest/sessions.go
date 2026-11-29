package rest

import (
	"net/http"
	"time"

	accountsservice "roombooking/services/accounts"
)

type signInBody struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

type signedInResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func signInHandler(service *accountsservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body signInBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := signInRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		signedIn, err := service.SignIn(r.Context(), request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, signedInResponse{
			Token:     string(signedIn.Token),
			ExpiresAt: signedIn.ExpiresAt.UTC().Format(time.RFC3339),
		})
	}
}

func signInRequestFrom(body signInBody) (accountsservice.SignInRequest, error) {
	email, password, err := credentialFieldsFrom(body.Email, body.Password)
	if err != nil {
		return accountsservice.SignInRequest{}, err
	}
	return accountsservice.SignInRequest{Email: email, Password: password}, nil
}

func signOutHandler(service *accountsservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := service.SignOut(r.Context(), callerTokenFrom(r.Context())); err != nil {
			WriteProblem(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
