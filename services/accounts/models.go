package accounts

type ID int64

type Role string

const RoleMember Role = "member"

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
