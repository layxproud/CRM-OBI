package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type EmployeeRepository struct {
	db *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

func (r *EmployeeRepository) GetByDepartment(ctx context.Context, deptID int) ([]model.Employee, error) {
	var result []model.Employee
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, department_id, last_name 
		FROM employees
		WHERE department_id = $1
		ORDER BY last_name`, deptID)
	if err != nil {
		return nil, fmt.Errorf("get employees: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.ID, &e.DepartmentID, &e.LastName); err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *EmployeeRepository) GetAll(ctx context.Context) ([]model.Employee, error) {
	var result []model.Employee
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, department_id, last_name 
		FROM employees
		ORDER BY last_name`)
	if err != nil {
		return nil, fmt.Errorf("get employees: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.ID, &e.DepartmentID, &e.LastName); err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *EmployeeRepository) GetByID(ctx context.Context, employeeID int) (*model.Employee, error) {
	var e model.Employee
	err := r.db.QueryRowContext(ctx, `
		SELECT id, department_id, last_name
		FROM employees
		WHERE id = $1`,
		employeeID,
	).Scan(&e.ID, &e.DepartmentID, &e.LastName)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("GetByID: %w", err)
	}
	return &e, nil
}

func (r *EmployeeRepository) PostEmployee(ctx context.Context, req *model.PostEmployeeRequest) (*model.PostEmployeeResponse, error) {
	var resp model.PostEmployeeResponse
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO employees (department_id, last_name) VALUES ($1, $2) RETURNING id`,
		req.DepartmentID, req.LastName).Scan(&resp.ID)
	if err != nil {
		return nil, fmt.Errorf("create employee: %w", err)
	}

	return &resp, nil
}
