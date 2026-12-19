package auth

import (
	"context"
	"database/sql"
	"errors"
	"jomnay-api/internal/category"
	"jomnay-api/pkg/dberr"
	"jomnay-api/pkg/responses"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type AuthRepo interface {
	CreateWithCategories(ctx context.Context, u *User, cats []category.Category) *responses.ErrorResponse
	FindByEmail(ctx context.Context, email string) (*User, *responses.ErrorResponse)
	FindByID(ctx context.Context, id int64) (*User, *responses.ErrorResponse)
}

type AuthRepoImpl struct {
	db *sqlx.DB
}

func NewAuthRepoImpl(db *sqlx.DB) *AuthRepoImpl {
	return &AuthRepoImpl{db: db}
}

// CreateWithCategories inserts the user and their starter categories in one transaction:
// either everything is saved, or nothing is.
func (r *AuthRepoImpl) CreateWithCategories(ctx context.Context, u *User, cats []category.Category) *responses.ErrorResponse {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return responses.NewErrorResponse("register_failed", err).WithStatus(http.StatusInternalServerError)
	}
	defer tx.Rollback() // undoes everything unless Commit succeeds

	userQuery := `
		INSERT INTO tbl_users (name, email, password_hash, default_currency)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`
	err = tx.QueryRowxContext(ctx, userQuery, u.Name, u.Email, u.PasswordHash, u.DefaultCurrency).
		Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if dberr.IsUniqueViolation(err) {
			return responses.NewErrorResponse("email_already_exists", err).WithStatus(http.StatusConflict)
		}
		return responses.NewErrorResponse("register_failed", err).WithStatus(http.StatusInternalServerError)
	}

	catQuery := `INSERT INTO tbl_categories (user_id, name, icon, color) VALUES ($1, $2, $3, $4)`
	for _, cat := range cats {
		if _, err := tx.ExecContext(ctx, catQuery, u.ID, cat.Name, cat.Icon, cat.Color); err != nil {
			return responses.NewErrorResponse("register_failed", err).WithStatus(http.StatusInternalServerError)
		}
	}

	if err := tx.Commit(); err != nil {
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
