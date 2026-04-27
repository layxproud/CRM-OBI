package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type EmployeeService struct {
	repo *repository.EmployeeRepository
}

func NewEmployeeService(repo *repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{repo: repo}
}

func (s *EmployeeService) GetByDepartment(ctx context.Context, deptID int) ([]model.Employee, error) {
	return s.repo.GetByDepartment(ctx, deptID)
}

func (s *EmployeeService) GetAll(ctx context.Context) ([]model.Employee, error) {
	return s.repo.GetAll(ctx)
}

func (s *EmployeeService) PostEmployee(ctx context.Context, req model.PostEmployeeRequest) (*model.PostEmployeeResponse, error) {
	return s.repo.PostEmployee(ctx, &req)
}
