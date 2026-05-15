package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type AuditService struct {
	repo *repository.AuditRepository
}

func NewAuditService(repo *repository.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) GetByDevice(ctx context.Context, deviceID int) ([]model.AuditEntry, error) {
	return s.repo.GetByDevice(ctx, deviceID)
}
