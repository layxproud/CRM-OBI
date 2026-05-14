package service

import (
	"context"
	"crm-obi/internal/model"
	"crm-obi/internal/repository"
	"fmt"
)

type PortalService struct {
	repo *repository.PortalRepository
}

func NewPortalService(repo *repository.PortalRepository) *PortalService {
	return &PortalService{repo: repo}
}

func (s *PortalService) GetNews(ctx context.Context) ([]model.News, error) {
	return s.repo.GetNews(ctx)
}

func (s *PortalService) PostNews(ctx context.Context, req *model.PostNewsRequest) (int, error) {
	if req.Title == "" {
		return 0, fmt.Errorf("title is required")
	}

	return s.repo.PostNews(ctx, req)
}

func (s *PortalService) UpdateNews(ctx context.Context, id int, req *model.UpdateNewsRequest) error {
	return s.repo.UpdateNews(ctx, id, req)
}

func (s *PortalService) DeleteNews(ctx context.Context, id int) error {
	return s.repo.DeleteNews(ctx, id)
}

func (s *PortalService) GetDocuments(ctx context.Context) ([]model.Document, error) {
	return s.repo.GetDocuments(ctx)
}

func (s *PortalService) PostDocument(ctx context.Context, req *model.PostDocumentRequest) (int, error) {
	if req.Title == "" {
		return 0, fmt.Errorf("title is required")
	}

	return s.repo.PostDocument(ctx, req)
}

func (s *PortalService) UpdateDocument(ctx context.Context, id int, req *model.PostDocumentRequest) error {
	return s.repo.UpdateDocument(ctx, id, req)
}

func (s *PortalService) DeleteDocument(ctx context.Context, id int) error {
	return s.repo.DeleteDocument(ctx, id)
}
