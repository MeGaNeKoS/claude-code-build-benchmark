package rest

import (
	"errors"
	"math"
	"net/http"
	"room-booking/services/accounts"
	"strconv"
	"strings"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var body credentials
	if err := decode(r, &body); err != nil {
		return err
	}
	token, err := s.identity.Login(r.Context(), body.Email, body.Password)
	if blocked, ok := errors.AsType[*accounts.Blocked](err); ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(blocked.RetryAfter.Seconds()))))
		return refusal(429, "sign_in_blocked", blocked.Error())
	}
	if err != nil {
		return accountFailure(err)
	}
	return send(w, 201, map[string]string{"token": token})
}

func bearer(r *http.Request) string {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return ""
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.identity.Logout(r.Context(), bearer(r)); err != nil {
		return accountFailure(err)
	}
	w.WriteHeader(204)
	return nil
}

type authorized func(http.ResponseWriter, *http.Request, accounts.Principal) error

func (s *Server) member(run authorized) endpoint {
	return func(w http.ResponseWriter, r *http.Request) error {
		principal, err := s.identity.Authenticate(r.Context(), bearer(r))
		if err != nil {
			return accountFailure(err)
		}
		return run(w, r, principal)
	}
}

func (s *Server) admin(run authorized) endpoint {
	return s.member(func(w http.ResponseWriter, r *http.Request, user accounts.Principal) error {
		if user.Role != accounts.Admin {
			return refusal(403, "permission_required", "Administrator access is required.")
		}
		return run(w, r, user)
	})
}
