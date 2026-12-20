package expense

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/responses"
)

type ExpenseRepo interface {
	Create(ctx context.Context, e *Expense) *responses.ErrorResponse
	GetByID(ctx context.Context, id, userID int64) (*Expense, *responses.ErrorResponse)
	Update(ctx context.Context, e *Expense) *responses.ErrorResponse
	Delete(ctx context.Context, id, userID int64) *responses.ErrorResponse
	List(ctx context.Context, f ExpenseFilter) ([]Expense, *responses.ErrorResponse)
}

type ExpenseRepoImpl struct {
	db *sqlx.DB
}

func NewExpenseRepoImpl(db *sqlx.DB) *ExpenseRepoImpl {
	return &ExpenseRepoImpl{db: db}
}

// selectExpense is shared by every read query: expense columns + category display info.
const selectExpense = `
	SELECT e.id, e.user_id, e.category_id, e.amount, e.currency, e.note, e.spent_at,
	       e.created_at, e.updated_at, e.deleted_at,
	       c.name AS category_name, c.icon AS category_icon, c.color AS category_color
	FROM tbl_expenses e
	JOIN tbl_categories c ON c.id = e.category_id`

// Create inserts an expense only if the category belongs to the same user.
func (r *ExpenseRepoImpl) Create(ctx context.Context, e *Expense) *responses.ErrorResponse {
	query := `
		INSERT INTO tbl_expenses (user_id, category_id, amount, currency, note, spent_at)
		SELECT $1, c.id, $3, $4, $5, $6
		FROM tbl_categories c
		WHERE c.id = $2 AND c.user_id = $1 AND c.deleted_at IS NULL
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowxContext(ctx, query, e.UserID, e.CategoryID, e.Amount, e.Currency, e.Note, e.SpentAt).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// the SELECT found no category of mine with that id → nothing was inserted
			return responses.NewErrorResponse("category_not_found", err).WithStatus(http.StatusBadRequest)
		}
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return nil
}

// GetByID returns one of the user's expenses.
func (r *ExpenseRepoImpl) GetByID(ctx context.Context, id, userID int64) (*Expense, *responses.ErrorResponse) {
	query := selectExpense + ` WHERE e.id = $1 AND e.user_id = $2 AND e.deleted_at IS NULL`

	var e Expense
	if err := r.db.GetContext(ctx, &e, query, id, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, responses.NewErrorResponse("expense_not_found", err).WithStatus(http.StatusNotFound)
		}
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return &e, nil
}

// update
func (r *ExpenseRepoImpl) Update(ctx context.Context, e *Expense) *responses.ErrorResponse {
	query := `UPDATE tbl_expenses e SET category_id = $1, amount = $2, currency = $3, note = $4, spent_at = $5, updated_at = NOW() WHERE e.id = $6 AND e.user_id = $7 AND e.deleted_at IS NULL AND EXISTS (SELECT 1 FROM tbl_categories c WHERE c.id = $1 AND c.user_id = $7 AND c.deleted_at IS NULL) RETURNING e.created_at, e.updated_at`

	err := r.db.QueryRowxContext(ctx, query, e.CategoryID, e.Amount, e.Currency, e.Note, e.SpentAt, e.ID, e.UserID).Scan(&e.UpdatedAt, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return responses.NewErrorResponse("expense_not_found", err).WithStatus(http.StatusNotFound)
		}
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return nil
}

// delete
func (r *ExpenseRepoImpl) Delete(ctx context.Context, id, userID int64) *responses.ErrorResponse {
	query := `UPDATE tbl_expenses SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	result, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	if affected == 0 {
		return responses.NewErrorResponse("expense_not_found", nil).WithStatus(http.StatusNotFound)
	}
	return nil
}

// list return the users' expenses in [from, to), newest first, after the cursor if given
func (r *ExpenseRepoImpl) List(ctx context.Context, f ExpenseFilter) ([]Expense, *responses.ErrorResponse) {
	query := selectExpense + ` WHERE e.user_id = $1 AND e.deleted_at IS NULL AND e.spent_at >= $2 AND e.spent_at < $3 AND ($4::bigint IS NULL OR e.category_id = $4)
			AND ($5::timestamptz IS NULL OR (e.spent_at, e.id) < ($5::timestamptz, $6::bigint)) ORDER BY e.spent_at DESC, e.id DESC LIMIT $7`

	var cursorTime *time.Time
	var cursorID *int64
	if f.Cursor != nil {
		cursorTime = &f.Cursor.SpentAt
		cursorID = &f.Cursor.ID
	}

	expenses := []Expense{}
	err := r.db.SelectContext(ctx, &expenses, query, f.UserId, f.From, f.To, f.CategoryID, cursorTime, cursorID, f.Limit)
	if err != nil {
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return expenses, nil
}
