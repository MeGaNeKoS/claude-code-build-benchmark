package rest

import (
	"net/http"

	accountsservice "roombooking/services/accounts"
)

type signUpBody struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

type accountResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func signUpHandler(service *accountsservice.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body signUpBody
		if err := decodeJSONBody(r, &body); err != nil {
			WriteProblem(w, r, err)
			return
		}
		request, err := signUpRequestFrom(body)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		account, err := service.SignUp(r.Context(), request)
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, accountResponse{ID: int64(account.ID), Email: string(account.Email)})
	}
}

func signUpRequestFrom(body signUpBody) (accountsservice.SignUpRequest, error) {
	if body.Email == nil {
		return accountsservice.SignUpRequest{}, missingFieldError("email")
	}
	if body.Password == nil {
		return accountsservice.SignUpRequest{}, missingFieldError("password")
	}
	return accountsservice.SignUpRequest{Email: *body.Email, Password: *body.Password}, nil
}

func missingFieldError(field string) error {
	return NewAppError(ProblemCodeRequestInvalid, "A required field is missing.",
		FieldError{Field: field, Code: "required", Detail: field + " is required."})
}
