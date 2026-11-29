package accounts

import "time"

type AccountID int64

type Account struct {
	ID        AccountID
	Email     Email
	CreatedAt time.Time
}

type NewAccount struct {
	Email        Email
	PasswordHash PasswordHash
	CreatedAt    time.Time
}

type SignUpInput struct {
	Email    string
	Password string
}
