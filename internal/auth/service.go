package auth

import (
	"context"
	"errors"

	"github.com/mehmetfdogan/mfdexchange/internal/config"
)

var (
	ErrUnauthorized   = errors.New("unauthorized")
	ErrInvalidSession = errors.New("invalid session")
	ErrUserNotFound   = errors.New("user not found")
)

type User struct {
	ID     string
	Email  string
	Traits map[string]any
}

type Service interface {
	ValidateSession(ctx context.Context, sessionToken string) (*User, error)

	Register(ctx context.Context, email, password string) (*User, error)

	Login(ctx context.Context, email, password string) (sessionToken string, err error)

	Logout(ctx context.Context, sessionToken string) error
}

func NewAuthService(cfg config.Service) (Service, error) {
	return newKratos(cfg), nil
}
