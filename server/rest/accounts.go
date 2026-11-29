package rest

import (
	"net/http"

	"roombooking/services/accounts"
)

const accountsPath = "/accounts"

type signUpRequest struct {
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

type accountResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func writeMissingCredentials(w http.ResponseWriter, r *http.Request) {
	WriteProblem(w, r, NewAppError(InvalidRequest, "email and password are required"))
}

func handleSignUp(service *accounts.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request signUpRequest
		if err := decodeJSON(r, &request); err != nil {
			WriteProblem(w, r, err)
			return
		}
		if request.Email == nil || request.Password == nil {
			writeMissingCredentials(w, r)
			return
		}
		account, err := service.SignUp(r.Context(), accounts.SignUpInput{Email: *request.Email, Password: *request.Password})
		if err != nil {
			WriteProblem(w, r, err)
			return
		}
		writeJSON(w, r, http.StatusCreated, accountResponse{ID: int64(account.ID), Email: string(account.Email)})
	}
}
