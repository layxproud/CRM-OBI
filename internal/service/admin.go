package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type AdminService struct {
	repo *repository.AdminRepository
}

func NewAdminService(repo *repository.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) GetOrphans(ctx context.Context) ([]model.OrphanDevice, error) {
	return s.repo.GetOrphans(ctx)
}

func (s *AdminService) GetUnsigned(ctx context.Context) ([]model.Device, error) {
	return s.repo.GetUnsigned(ctx)
}

func (s *AdminService) GetReady(ctx context.Context) ([]model.Device, error) {
	return s.repo.GetReady(ctx)
}
