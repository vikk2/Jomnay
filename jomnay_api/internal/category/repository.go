package category

import (
	"context"
	"database/sql"
	"errors"
	"jomnay-api/pkg/dberr"
	"jomnay-api/pkg/responses"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type CategoryRepo interface {
	List(ctx context.Context, userID int64) ([]Category, *responses.ErrorResponse)
	Create(ctx context.Context, cat *Category) *responses.ErrorResponse
	Update(ctx context.Context, cat *Category) *responses.ErrorResponse
	Delete(ctx context.Context, id, userID int64) *responses.ErrorResponse
}

type CategoryRepoImpl struct {
	db *sqlx.DB
}

func NewCategoryRepoImpl(db *sqlx.DB) *CategoryRepoImpl {
	return &CategoryRepoImpl{
		db: db,
	}
}

// List returns the user's active categories, sorted by name.
func (r *CategoryRepoImpl) List(ctx context.Context, userID int64) ([]Category, *responses.ErrorResponse) {
	query := `
		SELECT id, user_id, name, icon, color, created_at, updated_at, deleted_at
		FROM tbl_categories
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY name`

	categories := []Category{} // empty, not nil → JSON [] instead of null
	if err := r.db.SelectContext(ctx, &categories, query, userID); err != nil {
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return categories, nil
}

// Create inserts a category and fills in ID and timestamps.
func (r *CategoryRepoImpl) Create(ctx context.Context, cat *Category) *responses.ErrorResponse {
	query := `
		INSERT INTO tbl_categories (user_id, name, icon, color)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowxContext(ctx, query, cat.UserID, cat.Name, cat.Icon, cat.Color).
		Scan(&cat.ID, &cat.CreatedAt, &cat.UpdatedAt)
	if err != nil {
		if dberr.IsUniqueViolation(err) {
			return responses.NewErrorResponse("category_name_exists", err).WithStatus(http.StatusConflict)
		}
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return nil
}

// update a category
func (r *CategoryRepoImpl) Update(ctx context.Context, cat *Category) *responses.ErrorResponse {
	query := `UPDATE tbl_categories SET name = $1, icon = $2, color = $3, updated_at = NOW() WHERE id = $4 AND user_id = $5 AND deleted_at IS NULL RETURNING created_at, updated_at`

	err := r.db.QueryRowxContext(ctx, query, cat.Name, cat.Icon, cat.Color, cat.ID, cat.UserID).Scan(&cat.CreatedAt, &cat.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return responses.NewErrorResponse("category_not_found", err).WithStatus(http.StatusNotFound)
		}

		if dberr.IsUniqueViolation(err) {
			return responses.NewErrorResponse("category_name_exists", err).WithStatus(http.StatusConflict)
		}
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}

	return nil
}

// delete a category
func (r *CategoryRepoImpl) Delete(ctx context.Context, id, userID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_categories SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	result, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		// the query itself failed ex: db down,...
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}

	n, err := result.RowsAffected()
	if err != nil {
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	if n == 0 {
		// the query worked but matched nothing
		return responses.NewErrorResponse("category_not_found", nil).WithStatus(http.StatusNotFound)
	}


	return nil
}
