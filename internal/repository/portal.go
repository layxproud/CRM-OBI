package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type PortalRepository struct {
	db *sql.DB
}

func NewPortalRepository(db *sql.DB) *PortalRepository {
	return &PortalRepository{db: db}
}

func (r *PortalRepository) GetNews(ctx context.Context) ([]model.News, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, excerpt, content, created_at
		FROM portal_news
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("GetNews: %w", err)
	}
	defer rows.Close()

	var result []model.News
	for rows.Next() {
		var n model.News
		if err := rows.Scan(
			&n.ID, &n.Title, &n.Excerpt, &n.Content, &n.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan news: %w", err)
		}
		result = append(result, n)
	}

	return result, rows.Err()
}

func (r *PortalRepository) PostNews(ctx context.Context, req *model.PostNewsRequest) (int, error) {
	var id int

	err := r.db.QueryRowContext(ctx,
		`INSERT INTO portal_news (title, excerpt, content)
		VALUES ($1, $2, $3)
		RETURNING id`, req.Title, req.Excerpt, req.Content).Scan(&id)

	return id, err
}

func (r *PortalRepository) UpdateNews(ctx context.Context, id int, req *model.UpdateNewsRequest) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE portal_news SET title = $1, excerpt = $2, content = $3 
		WHERE id = $4`,
		req.Title, req.Excerpt, req.Content, id)
	return err
}

func (r *PortalRepository) DeleteNews(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM portal_news WHERE id = $1`, id)
	return err
}

func (r *PortalRepository) GetDocuments(ctx context.Context) ([]model.Document, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, type, link FROM portal_documents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Document
	for rows.Next() {
		var d model.Document
		if err := rows.Scan(
			&d.ID, &d.Title, &d.Type, &d.Link,
		); err != nil {
			return nil, err
		}
		result = append(result, d)
	}

	return result, nil
}

func (r *PortalRepository) PostDocument(ctx context.Context, req *model.PostDocumentRequest) (int, error) {
	var id int

	err := r.db.QueryRowContext(ctx,
		`INSERT INTO portal_documents (title, type, link)
		VALUES ($1, $2, $3)
		RETURNING id`, req.Title, req.Type, req.Link).Scan(&id)

	return id, err
}

func (r *PortalRepository) UpdateDocument(ctx context.Context, id int, req *model.PostDocumentRequest) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE portal_documents SET title = $1, type = $2, link = $3 
		WHERE id = $4`, req.Title, req.Type, req.Link, id)
	return err
}

func (r *PortalRepository) DeleteDocument(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM portal_documents WHERE id = $1`, id)
	return err
}
