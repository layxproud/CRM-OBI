package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type JournalService struct {
	repo *repository.JournalRepository
}

func NewJournalService(repo *repository.JournalRepository) *JournalService {
	return &JournalService{repo: repo}
}

func (s *JournalService) GetJournals(ctx context.Context) ([]model.Journal, error) {
	return s.repo.GetJournals(ctx)
}

func (s *JournalService) PostJournal(ctx context.Context, req model.PostJournalRequest) (*model.PostJournalResponse, error) {
	return s.repo.PostJournal(ctx, &req)
}

func (s *JournalService) GetJournalEntries(ctx context.Context, id int) ([]model.Device, error) {
	return s.repo.GetJournalEntries(ctx, id)
}
