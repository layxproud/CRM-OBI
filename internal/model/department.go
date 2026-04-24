package model

type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PostDepartmentRequest struct {
	Name string `json:"name"`
}

type PostDepartmentResponse struct {
	ID int `json:"id"`
}
