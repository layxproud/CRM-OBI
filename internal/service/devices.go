package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type DeviceService struct {
	repo *repository.DeviceRepository
}

func NewDeviceService(repo *repository.DeviceRepository) *DeviceService {
	return &DeviceService{repo: repo}
}

func (s *DeviceService) SearchByAccountingNumber(ctx context.Context, number string) (*model.Device, error) {
	device, err := s.repo.SearchByAccountingNumber(ctx, number)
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

func (s *DeviceService) RegisterDevice(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	switch req.DeviceType {
	case "MNI":
		return s.registerMNI(ctx, req)
	case "ZMNI":
		return s.registerZMNI(ctx, req)
	case "DISK":
		return s.registerDisk(ctx, req)
	default:
		return 0, fmt.Errorf("unknown device_type")
	}
}

func (s *DeviceService) registerMNI(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	if req.Name == nil {
		return 0, fmt.Errorf("name is required for MNI")
	}

	return s.repo.RegisterMNI(ctx, req)
}

func (s *DeviceService) registerZMNI(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	if req.FactoryNumber == nil {
		return 0, fmt.Errorf("factory_number is required for ZMNI")
	}
	if req.PIN == nil {
		return 0, fmt.Errorf("pin is required for ZMNI")
	}
	if req.Password == nil {
		return 0, fmt.Errorf("password is required for ZMNI")
	}

	return s.repo.RegisterZMNI(ctx, req)
}

func (s *DeviceService) registerDisk(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	if req.DiskType == nil {
		return 0, fmt.Errorf("disk_type is required for disk")
	}
	if req.SecrecyLevel == nil {
		return 0, fmt.Errorf("secrecy_level is required for disk")
	}
	return s.repo.RegisterDisk(ctx, req)
}
