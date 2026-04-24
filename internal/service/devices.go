package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"errors"
)

var ErrDeviceNotFound = errors.New("device not found")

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
		return nil, ErrDeviceNotFound
	}

	return device, nil
}
