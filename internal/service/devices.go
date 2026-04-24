package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"errors"
)

var ErrNotFound = errors.New("device not found")

type DeviceService struct {
	repo *repository.DeviceRepository
}

func NewDeviceService(repo *repository.DeviceRepository) *DeviceService {
	return &DeviceService{repo: repo}
}

func (s *DeviceService) GetByAccountingNumber(ctx context.Context, number string) (*model.Device, error) {
	device, err := s.repo.GetByAccountingNumber(ctx, number)
	if err != nil {
		return nil, err
	}

	if device == nil {
		return nil, ErrNotFound
	}

	return device, nil
}

func (s *DeviceService) SearchByLastName(ctx context.Context, lastName string) ([]model.Device, error) {
	return s.repo.SearchByLastName(ctx, lastName)
}

func (s *DeviceService) SearchByDepartment(ctx context.Context, deptID int) ([]model.Device, error) {
	return s.repo.SearchByDepartment(ctx, deptID)
}
