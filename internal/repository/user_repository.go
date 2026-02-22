package repository

import (
	"context"
	"database/sql"

	"sharppay/internal/model"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (email, password, tag) VALUES (?, ?, ?) RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, user.Email, user.Password, user.Tag).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	var user model.User
	query := `SELECT id, email, password, tag, created_at, updated_at FROM users WHERE id = ?`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Email, &user.Password, &user.Tag, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	query := `SELECT id, email, password, tag, created_at, updated_at FROM users WHERE email = ?`
	err := r.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.Password, &user.Tag, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) GetByTag(ctx context.Context, tag string) (*model.User, error) {
	var user model.User
	query := `SELECT id, email, password, tag, created_at, updated_at FROM users WHERE tag = ?`
	err := r.db.QueryRowContext(ctx, query, tag).Scan(&user.ID, &user.Email, &user.Password, &user.Tag, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
