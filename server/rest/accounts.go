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
	email, password, err := credentialFieldsFrom(body.Email, body.Password)
	if err != nil {
		return accountsservice.SignUpRequest{}, err
	}
	return accountsservice.SignUpRequest{Email: email, Password: password}, nil
}

func credentialFieldsFrom(email, password *string) (string, string, error) {
	if email == nil {
		return "", "", missingFieldError("email")
	}
	if password == nil {
		return "", "", missingFieldError("password")
	}
	return *email, *password, nil
}

func missingFieldError(field string) error {
	return NewAppError(ProblemCodeRequestInvalid, "A required field is missing.",
		FieldError{Field: field, Code: "required", Detail: field + " is required."})
}
