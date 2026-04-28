package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

var validStatuses = map[string]bool{
	"READY": true, "ACTIVE": true, "RETURNED": true,
	"TRANSFERRED": true, "DESTROYED": true, "WRITTEN_OFF": true,
}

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

func (s *DeviceService) GetByLastName(ctx context.Context, lastName string) ([]model.Device, error) {
	return s.repo.GetByLastName(ctx, lastName)
}

func (s *DeviceService) GetByDepartment(ctx context.Context, deptID int) ([]model.Device, error) {
	return s.repo.GetByDepartment(ctx, deptID)
}

func (s *DeviceService) PostDevice(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	switch req.DeviceType {
	case "MNI":
		return s.postMNI(ctx, req)
	case "ZMNI":
		return s.postZMNI(ctx, req)
	case "DISK":
		return s.postDisk(ctx, req)
	default:
		return 0, fmt.Errorf("unknown device_type")
	}
}

func (s *DeviceService) postMNI(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	if req.Name == nil {
		return 0, fmt.Errorf("name is required for MNI")
	}

	return s.repo.PostMNI(ctx, req)
}

func (s *DeviceService) postZMNI(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	if req.FactoryNumber == nil {
		return 0, fmt.Errorf("factory_number is required for ZMNI")
	}
	if req.PIN == nil {
		return 0, fmt.Errorf("pin is required for ZMNI")
	}
	if req.Password == nil {
		return 0, fmt.Errorf("password is required for ZMNI")
	}

	return s.repo.PostZMNI(ctx, req)
}

func (s *DeviceService) postDisk(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	if req.DiskType == nil {
		return 0, fmt.Errorf("disk_type is required for disk")
	}
	if req.SecrecyLevel == nil {
		return 0, fmt.Errorf("secrecy_level is required for disk")
	}
	return s.repo.PostDisk(ctx, req)
}

func (s *DeviceService) Sign(ctx context.Context, id int) error {
	return s.repo.Sign(ctx, id)
}

func (s *DeviceService) UpdateStatus(ctx context.Context, deviceID int, req *model.UpdateStatusRequest) error {
	if !validStatuses[req.Status] {
		return fmt.Errorf("недопустимый статус: %s", req.Status)
	}
	return s.repo.UpdateStatus(ctx, deviceID, req)
}

func (s *DeviceService) UpdateEmployee(ctx context.Context, deviceID int, req *model.UpdateEmployeeRequest) error {
	return s.repo.UpdateEmployee(ctx, deviceID, req)
}
