package accounts

import "time"

type ID int64

type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

type Account struct {
	ID    ID
	Email Email
	Role  Role
}

type PasswordHash struct {
	Algorithm string
	Rounds    int
	Salt      []byte
	Digest    []byte
}

type Identity struct {
	Account Account
	Hash    PasswordHash
}

type TokenDigest [32]byte

type Actor Account

type Principal struct {
	Actor       Actor
	TokenDigest TokenDigest
}

type Session struct {
	Token     BearerToken
	ExpiresAt time.Time
}

type SessionRecord struct {
	Digest    TokenDigest
	AccountID ID
	ExpiresAt time.Time
}

type FailureWindow struct {
	Count  int
	Oldest time.Time
}
