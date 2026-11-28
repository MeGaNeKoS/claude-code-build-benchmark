package rest

import (
	"net/http"
	"time"

	"roombooking/services/accounts"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type accountResponse struct {
	ID        accounts.AccountID `json:"id"`
	Email     accounts.Email     `json:"email"`
	Role      accounts.Role      `json:"role"`
	CreatedAt string             `json:"created_at"`
}

type tokenResponse struct {
	Token accounts.Token `json:"token"`
}

func registerAccountRoutes(mux *http.ServeMux, deps Dependencies) {
	mux.Handle("POST /v1/accounts", signUp(deps))
	mux.Handle("POST /v1/sessions", signIn(deps))
	mux.Handle("DELETE /v1/sessions/current", requireCaller(deps.Accounts, signOut(deps)))
}

func signUp(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body credentialsRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		account, err := deps.Accounts.SignUp(r.Context(), body.Email, body.Password)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toAccountResponse(account, deps.Location))
	}
}

func toAccountResponse(account accounts.Account, location *time.Location) accountResponse {
	return accountResponse{
		ID:        account.ID,
		Email:     account.Email,
		Role:      account.Role,
		CreatedAt: formatInstant(account.CreatedAt, location),
	}
}

func signIn(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body credentialsRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		token, err := deps.Accounts.SignIn(r.Context(), body.Email, body.Password)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, tokenResponse{Token: token})
	}
}

func signOut(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		token, err := bearerToken(r)
		if err != nil {
			return err
		}
		if err := deps.Accounts.SignOut(r.Context(), token); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}
