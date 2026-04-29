package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) PostUser(ctx context.Context, req model.PostUserRequest) (*model.PostUserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	return s.repo.PostUser(ctx, req.Username, string(hash), req.Role)
}
