package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type DepartmentService struct {
	repo *repository.DepartmentRepository
}

func NewDepartmentService(repo *repository.DepartmentRepository) *DepartmentService {
	return &DepartmentService{repo: repo}
}

func (s *DepartmentService) GetDepartments(ctx context.Context) ([]model.Department, error) {
	return s.repo.GetDepartments(ctx)
}

func (s *DepartmentService) PostDepartments(ctx context.Context, req model.PostDepartmentRequest) (*model.PostDepartmentResponse, error) {
	return s.repo.PostDepartments(ctx, req)
}
