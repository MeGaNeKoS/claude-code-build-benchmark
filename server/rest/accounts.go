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
	code, ok := errors.AsType[accounts.Refusal](err)
	if !ok {
		return err
	}
	switch code {
	case accounts.ErrCredentials:
		return refusal(401, string(code), "Incorrect email or password.")
	case accounts.ErrSession:
		return refusal(401, string(code), "Provide a valid bearer token.")
	case accounts.ErrEmail:
		return invalid("email", string(code), "Provide an ASCII email address with a domain, up to 254 bytes.")
	case accounts.ErrPassword:
		return invalid("password", string(code), "Password must contain 12 to 128 characters.")
	case accounts.ErrEmailTaken:
		return refusal(409, string(code), "Email is already registered.")
	default:
		return err
	}
}
