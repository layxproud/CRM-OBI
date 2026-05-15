package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"errors"
	"fmt"

	"github.com/rs/zerolog/log"
)

var ErrNotFound = errors.New("not found")

var validStatuses = map[string]bool{
	"READY": true, "ACTIVE": true, "RETURNED": true,
	"TRANSFERRED": true, "DESTROYED": true, "WRITTEN_OFF": true,
}

type DeviceService struct {
	repo         *repository.DeviceRepository
	auditRepo    *repository.AuditRepository
	employeeRepo *repository.EmployeeRepository
}

func NewDeviceService(repo *repository.DeviceRepository,
	auditRepo *repository.AuditRepository,
	employeeRepo *repository.EmployeeRepository) *DeviceService {
	return &DeviceService{repo: repo, auditRepo: auditRepo, employeeRepo: employeeRepo}
}

func (s *DeviceService) Search(ctx context.Context, number, lastName, deptIdStr string) ([]model.Device, error) {
	return s.repo.Search(ctx, number, lastName, deptIdStr)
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

func (s *DeviceService) UpdateStatus(ctx context.Context, deviceID int, newStatus string, userID int) error {
	current, err := s.repo.GetByID(ctx, deviceID)
	if err != nil {
		return err
	}

	if !validStatuses[newStatus] {
		return fmt.Errorf("недопустимый статус: %s", newStatus)
	}

	if err := s.repo.UpdateStatus(ctx, deviceID, newStatus); err != nil {
		return err
	}

	if err := s.auditRepo.Log(ctx, model.AuditLogEntry{
		Entity:   "device",
		EntityID: deviceID,
		Action:   "status_changed",
		OldValue: &current.Status,
		NewValue: &newStatus,
		UserID:   userID,
	}); err != nil {
		log.Error().Err(err).Msg("audit log failed")
	}

	return nil
}

func (s *DeviceService) UpdateEmployee(ctx context.Context, deviceID, employeeID, userID int) error {
	current, err := s.repo.GetByID(ctx, deviceID)
	if err != nil {
		return err
	}

	// Новый сотрудник — чтобы записать фамилию в audit
	newEmployee, err := s.employeeRepo.GetByID(ctx, employeeID)
	if err != nil {
		return err
	}
	if newEmployee == nil {
		return fmt.Errorf("сотрудник %d не найден", employeeID)
	}

	if err := s.repo.UpdateEmployee(ctx, deviceID, employeeID); err != nil {
		return err
	}

	if err := s.auditRepo.Log(ctx, model.AuditLogEntry{
		Entity:   "device",
		EntityID: deviceID,
		Action:   "employee_changed",
		OldValue: &current.LastName,
		NewValue: &newEmployee.LastName,
		UserID:   userID,
	}); err != nil {
		log.Error().Err(err).Msg("audit log failed")
	}

	return nil
}
