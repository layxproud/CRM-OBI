package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) PostUser(ctx context.Context, username, pwdHash, role string) (*model.PostUserResponse, error) {
	var resp model.PostUserResponse
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (username, password_hash, role) VALUES ($1, $2, $3) RETURNING id`,
		username, pwdHash, role).Scan(&resp.ID)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return &resp, nil
}
