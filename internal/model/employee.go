package model

type Employee struct {
	ID           int    `json:"id"`
	DepartmentID int    `json:"department_id"`
	LastName     string `json:"last_name"`
}

type CreateEmployeeRequest struct {
	DepartmentID int    `json:"department_id"`
	LastName     string `json:"last_name"`
}
