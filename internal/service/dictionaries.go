package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
)

type DictionaryService struct {
	repo *repository.DictionaryRepository
}

func NewDictionaryService(repo *repository.DictionaryRepository) *DictionaryService {
	return &DictionaryService{repo: repo}
}

func (s *DictionaryService) GetDictionaries(ctx context.Context) (*model.Dictionaries, error) {
	return s.repo.GetDictionaries(ctx)
}
