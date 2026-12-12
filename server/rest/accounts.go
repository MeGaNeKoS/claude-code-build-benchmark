package rest

import (
	"errors"
	"net/http"
	"time"

	"room-booking/services/accounts"
)

type credentialsBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type accountBody struct {
	ID    accounts.ID    `json:"id"`
	Email accounts.Email `json:"email"`
	Role  accounts.Role  `json:"role"`
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) error {
	var input credentialsBody
	if err := decodeJSON(w, r, &input); err != nil {
		return err
	}
	credentials, err := accounts.NewCredentials(input.Email, input.Password)
	if err != nil {
		return accountProblem(err)
	}
	member, err := s.accounts.Signup(r.Context(), credentials)
	if err != nil {
		return accountProblem(err)
	}
	return writeJSON(w, http.StatusCreated, accountBody{ID: member.ID, Email: member.Email, Role: member.Role})
}

func accountProblem(err error) error {
	var validation *accounts.ValidationError
	var blocked *accounts.RateLimited
	switch {
	case errors.As(err, &validation):
		fields := make([]fieldError, 0, len(validation.Fields))
		for _, field := range validation.Fields {
			fields = append(fields, fieldError{Field: field.Field, Code: field.Code, Detail: field.Detail})
		}
		return &problem{category: requestInvalid, detail: "Correct the indicated fields.", fields: fields}
	case errors.Is(err, accounts.ErrEmailInUse):
		return &problem{category: emailInUse, detail: "Use a different email address or sign in."}
	case errors.Is(err, accounts.ErrInvalidCredentials):
		return &problem{category: invalidCredentials, detail: "Sign in with a valid email and password."}
	case errors.Is(err, accounts.ErrAuthorizationInvalid):
		return &problem{category: authorizationInvalid, detail: "Send a valid bearer token or sign in again."}
	case errors.As(err, &blocked):
		seconds := int64((blocked.Remaining + time.Second - 1) / time.Second)
		return &problem{category: rateLimited, detail: "Try again after the number of seconds in Retry-After.", retryAfterSeconds: seconds}
	case errors.Is(err, accounts.ErrStorageUnavailable):
		return &problem{category: storageUnavailable, detail: "Storage is temporarily busy. Try again."}
	default:
		return err
	}
}
