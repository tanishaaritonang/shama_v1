package repository

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/jmoiron/sqlx"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, name, email, password string) (*entity.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GetUserByID(ctx context.Context, id int64) (*entity.User, error)
}

type authRepository struct {
	db *sqlx.DB
}

func NewAuthRepository(db *sqlx.DB) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateUser(ctx context.Context, name, email, password string) (*entity.User, error) {
	var user entity.User
	query := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id, name, email, password, created_at, updated_at`
	
	err := r.db.QueryRowxContext(ctx, query, name, email, password).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *authRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	query := `SELECT id, name, email, password, created_at, updated_at FROM users WHERE email = $1 LIMIT 1`
	
	err := r.db.QueryRowxContext(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

func (r *authRepository) GetUserByID(ctx context.Context, id int64) (*entity.User, error) {
	var user entity.User
	query := `SELECT id, name, email, password, created_at, updated_at FROM users WHERE id = $1 LIMIT 1`
	
	err := r.db.QueryRowxContext(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}
