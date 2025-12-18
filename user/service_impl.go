package user

import (
	"context"
)

type service struct {
	userRepo *Repo
}

func NewService(userRepo *Repo) Service {
	return &service{
		userRepo: userRepo,
	}
}

func (s *service) CreateUser(ctx context.Context, email string, role Role, assets []string) (*User, error) {
	return s.userRepo.CreateUser(ctx, email, role)
}

func (s *service) GetOrCreateUser(ctx context.Context, email string, role Role, assets []string) (*User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user != nil {
		return user, nil
	}

	return s.CreateUser(ctx, email, role, assets)
}

func (s *service) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *service) GetUserById(ctx context.Context, id int64) (*User, error) {
	user, err := s.userRepo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
