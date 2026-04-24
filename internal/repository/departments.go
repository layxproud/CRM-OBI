package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type DepartmentRepository struct {
	db *sql.DB
}

func NewDepartmentRepository(db *sql.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) GetDepartments(ctx context.Context) ([]model.Department, error) {
	var result []model.Department
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM departments`)
	if err != nil {
		return nil, fmt.Errorf("get departments: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d model.Department
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *DepartmentRepository) PostDepartments(ctx context.Context, req model.PostDepartmentRequest) (*model.PostDepartmentResponse, error) {
	var resp model.PostDepartmentResponse
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO departments (name) VALUES ($1) RETURNING id`,
		req.Name,
	).Scan(&resp.ID)
	if err != nil {
		return nil, fmt.Errorf("create department: %w", err)
	}

	return &resp, nil
}
