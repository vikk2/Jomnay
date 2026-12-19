package auth

import (
	"context"
	"database/sql"
	"errors"
	"jomnay-api/pkg/responses"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type AuthRepo interface {
	Create(ctx context.Context, u *User) *responses.ErrorResponse
	FindByEmail(ctx context.Context, email string) (*User, *responses.ErrorResponse)
	FindByID(ctx context.Context, id int64) (*User, *responses.ErrorResponse)
}

type AuthRepoImpl struct {
	db *sqlx.DB
}

func NewAuthRepoImpl(db *sqlx.DB) *AuthRepoImpl {
	return &AuthRepoImpl{db: db}
}

// create inserts a user anf fills in ID, CreatedAt and UpdatedAt
func (r *AuthRepoImpl) Create(ctx context.Context, u *User) *responses.ErrorResponse {
	query := `INSERT INTO tbl_users (name, email, password_hash, default_currency) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`

	err := r.db.QueryRowxContext(ctx, query, u.Name, u.Email, u.PasswordHash, u.DefaultCurrency).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		// the email is already registered
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return responses.NewErrorResponse("email_already_exists", err).WithStatus(http.StatusConflict)
		}
		return responses.NewErrorResponse("register_failed", err).WithStatus(http.StatusInternalServerError)
	}
	return nil
}

func (r *AuthRepoImpl) FindByEmail(ctx context.Context, email string) (*User, *responses.ErrorResponse) {
	query := `SELECT id, name, email, password_hash, default_currency, created_at, updated_at, deleted_at FROM tbl_users WHERE LOWER(email) = $1 AND deleted_at is NULL`

	var u User
	if err := r.db.GetContext(ctx, &u, query, email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, responses.NewErrorResponse("user_not_found", err).WithStatus(http.StatusNotFound)
		}
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return &u, nil
}

func (r *AuthRepoImpl) FindByID(ctx context.Context, id int64) (*User, *responses.ErrorResponse) {
	query := `SELECT id, name, email, password_hash, default_currency, created_at, updated_at, deleted_at FROM tbl_users WHERE id = $1 AND deleted_at is NULL`

	var u User
	if err := r.db.GetContext(ctx, &u, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, responses.NewErrorResponse("user_not_found", err).WithStatus(http.StatusNotFound)
		}
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return &u, nil
}
