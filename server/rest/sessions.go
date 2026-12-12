package rest

import (
	"net/http"
	"strings"
	"time"

	"room-booking/services/accounts"
)

type sessionBody struct {
	AccessToken accounts.BearerToken `json:"access_token"`
	TokenType   string               `json:"token_type"`
	ExpiresAt   string               `json:"expires_at"`
}

func (s *Server) signin(w http.ResponseWriter, r *http.Request) error {
	var input credentialsBody
	if err := decodeJSON(w, r, &input); err != nil {
		return err
	}
	credentials, err := accounts.NewSignInCredentials(input.Email, input.Password)
	if err != nil {
		return accountProblem(err)
	}
	session, err := s.accounts.SignIn(r.Context(), credentials)
	if err != nil {
		return accountProblem(err)
	}
	return writeJSON(w, http.StatusOK, sessionBody{AccessToken: session.Token, TokenType: "Bearer", ExpiresAt: session.ExpiresAt.Format(time.RFC3339)})
}

type signedInEndpoint func(http.ResponseWriter, *http.Request, accounts.Principal) error

func (s *Server) signedIn(action signedInEndpoint) endpoint {
	return func(w http.ResponseWriter, r *http.Request) error {
		principal, err := s.authenticate(r)
		if err != nil {
			closeUnreadBody(w, r)
			return err
		}
		return action(w, r, principal)
	}
}

func (s *Server) authenticate(r *http.Request) (accounts.Principal, error) {
	headers := r.Header.Values("Authorization")
	if len(headers) == 0 {
		return accounts.Principal{}, &problem{category: authorizationRequired, detail: "Send a bearer token in the Authorization header."}
	}
	token, err := readBearerToken(headers)
	if err != nil {
		return accounts.Principal{}, accountProblem(err)
	}
	principal, err := s.accounts.Authenticate(r.Context(), token)
	return principal, accountProblem(err)
}

func readBearerToken(headers []string) (accounts.BearerToken, error) {
	if len(headers) != 1 {
		return "", accounts.ErrAuthorizationInvalid
	}
	words := strings.Fields(headers[0])
	if len(words) != 2 || !strings.EqualFold(words[0], "Bearer") {
		return "", accounts.ErrAuthorizationInvalid
	}
	return accounts.ParseBearerToken(words[1])
}

func (s *Server) signout(w http.ResponseWriter, r *http.Request, principal accounts.Principal) error {
	if err := rejectBody(w, r); err != nil {
		return err
	}
	if err := s.accounts.SignOut(r.Context(), principal); err != nil {
		return accountProblem(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
