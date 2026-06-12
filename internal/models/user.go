package models

import (
	"errors"
	"regexp"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// User соответствует таблице users.
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

// RegisterInput используется при регистрации пользователя.
type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate проверяет корректность полей при регистрации.
func (in *RegisterInput) Validate() error {
	if len(in.Username) < 3 || len(in.Username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}
	if !emailRegex.MatchString(in.Email) {
		return errors.New("invalid email format")
	}
	if len(in.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

// LoginInput используется при аутентификации.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
