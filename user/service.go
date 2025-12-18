package user

import (
	"context"
)

type Service interface {
	CreateUser(ctx context.Context, email string, role Role, assets []string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserById(ctx context.Context, id int64) (*User, error)
}
