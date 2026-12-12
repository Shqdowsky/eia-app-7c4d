package auth

import "errors"

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

var (
	ErrEmailTaken         = errors.New("email is already taken")
	ErrNotFound           = errors.New("user not found")
	ErrInvalidCredentials = errors.New("wrong email or password")
	ErrInvalidEmail       = errors.New("email must be a plain address of at most 254 characters")
	ErrInvalidPassword    = errors.New("password must be 8 to 72 bytes")
)
