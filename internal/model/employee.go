package model

type Employee struct {
	ID           int    `json:"id"`
	DepartmentID int    `json:"department_id"`
	LastName     string `json:"last_name"`
}

type PostEmployeeRequest struct {
	DepartmentID int    `json:"department_id"`
	LastName     string `json:"last_name"`
}

type PostEmployeeResponse struct {
	ID int `json:"id"`
}
