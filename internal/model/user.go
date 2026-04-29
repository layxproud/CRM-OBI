package model

type PostUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type PostUserResponse struct {
	ID int `json:"id"`
}
