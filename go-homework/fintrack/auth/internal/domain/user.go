package domain

import (
	"errors"
	"regexp"
)

var (
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid login or password")
)

var loginPattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

type User struct {
	ID           int64
	Login        string
	PasswordHash string
}

func ValidateCredentials(login, password string) error {
	if !loginPattern.MatchString(login) {
		return errors.New("login must contain 3-50 letters, digits or underscores")
	}

	if len(password) < 8 || len(password) > 72 {
		return errors.New("password must contain 8-72 bytes")
	}

	return nil
}
