package summary

import (
	"context"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/responses"
)

type SummaryRepo interface {
	ByCategory(ctx context.Context, userID int64, from, to time.Time) ([]CategoryTotal, *responses.ErrorResponse)
}

type SummaryRepoImpl struct {
	db *sqlx.DB
}

func NewSummaryRepoImpl(db *sqlx.DB) *SummaryRepoImpl {
	return &SummaryRepoImpl{db: db}
}

// ByCategory sums the user's expenses per category and currency in [from, to).
func (r *SummaryRepoImpl) ByCategory(ctx context.Context, userID int64, from, to time.Time) ([]CategoryTotal, *responses.ErrorResponse) {
	query := `
		SELECT c.id    AS category_id,
		       c.name  AS category_name,
		       c.icon  AS category_icon,
		       c.color AS category_color,
		       e.currency,
		       SUM(e.amount)::bigint AS amount,
		       COUNT(*)              AS count
		FROM tbl_expenses e
		JOIN tbl_categories c ON c.id = e.category_id
		WHERE e.user_id = $1
		  AND e.deleted_at IS NULL
		  AND e.spent_at >= $2 AND e.spent_at < $3
		GROUP BY c.id, c.name, c.icon, c.color, e.currency
		ORDER BY e.currency DESC, amount DESC`

	totals := []CategoryTotal{}
	if err := r.db.SelectContext(ctx, &totals, query, userID, from, to); err != nil {
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}
	return totals, nil
}
