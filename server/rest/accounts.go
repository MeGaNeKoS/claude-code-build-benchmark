package rest

import (
	"errors"
	"net/http"
	"room-booking/services/accounts"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) Accounts(service *accounts.Service) {
	s.identity = service
	s.route("/v1/sessions", methods{"POST": s.login})
	s.route("/v1/sessions/current", methods{"DELETE": s.logout})
	s.route("/v1/accounts", methods{"POST": func(w http.ResponseWriter, r *http.Request) error {
		var body credentials
		if err := decode(r, &body); err != nil {
			return err
		}
		principal, err := service.Register(r.Context(), body.Email, body.Password)
		if err != nil {
			return accountFailure(err)
		}
		return send(w, 201, map[string]any{"id": principal.ID, "email": principal.Email, "role": principal.Role})
	}})
}

func accountFailure(err error) error {
	switch {
	case errors.Is(err, accounts.ErrCredentials):
		return refusal(401, "invalid_credentials", err.Error())
	case errors.Is(err, accounts.ErrSession):
		return refusal(401, "invalid_session", err.Error())
	case errors.Is(err, accounts.ErrEmail):
		return invalid("email", "invalid_email", err.Error())
	case errors.Is(err, accounts.ErrPassword):
		return invalid("password", "invalid_password", err.Error())
	case errors.Is(err, accounts.ErrEmailTaken):
		return refusal(409, "email_taken", err.Error())
	default:
		return err
	}
}
