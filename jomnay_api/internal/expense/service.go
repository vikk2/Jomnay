package expense

import (
	"context"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/cursor"
	"jomnay-api/pkg/responses"
	"jomnay-api/pkg/share"
	"jomnay-api/pkg/utils"
)

type ExpenseService interface {
	Create(ctx context.Context, uCtx *share.UserContext, req *ExpenseRequest) (*Expense, *responses.ErrorResponse)
	Get(ctx context.Context, uCtx *share.UserContext, id int64) (*Expense, *responses.ErrorResponse)
	Update(ctx context.Context, uCtx *share.UserContext, id int64, req *ExpenseRequest) (*Expense, *responses.ErrorResponse)
	Delete(ctx context.Context, uCtx *share.UserContext, id int64) *responses.ErrorResponse
	List(ctx context.Context, uCtx *share.UserContext, req *expenseListRequest) (*ExpensePage, *responses.ErrorResponse)
}

type ExpenseServiceImpl struct {
	Repo ExpenseRepo
	loc  *time.Location
}

func NewExpenseServiceImpl(db *sqlx.DB) *ExpenseServiceImpl {
	loc, err := time.LoadLocation(utils.GetEnv("TIME_ZONE", "Asia/Phnom_Penh"))
	if err != nil {
		log.Fatalf("load time zone: %v", err)
	}
	return &ExpenseServiceImpl{Repo: NewExpenseRepoImpl(db), loc: loc}
}

const defaultPageSize = 20

// Create saves the expense, then reloads it so the reply includes the category info.
func (s *ExpenseServiceImpl) Create(ctx context.Context, uCtx *share.UserContext, req *ExpenseRequest) (*Expense, *responses.ErrorResponse) {
	e := &Expense{
		UserID:     uCtx.UserID,
		CategoryID: req.CategoryID,
		Amount:     req.Amount,
		Currency:   req.Currency,
		Note:       req.Note,
		SpentAt:    req.SpentAt,
	}
	if errRes := s.Repo.Create(ctx, e); errRes != nil {
		return nil, errRes
	}
	return s.Repo.GetByID(ctx, e.ID, uCtx.UserID)
}

// get returns one of the user's expenses, including its category info. If not found, returns nil + 404.
func (s *ExpenseServiceImpl) Get(ctx context.Context, uCtx *share.UserContext, id int64) (*Expense, *responses.ErrorResponse) {
	return s.Repo.GetByID(ctx, id, uCtx.UserID)
}

// update
func (s *ExpenseServiceImpl) Update(ctx context.Context, uCtx *share.UserContext, id int64, req *ExpenseRequest) (*Expense, *responses.ErrorResponse) {
	e := &Expense{
		ID:         id,
		UserID:     uCtx.UserID,
		CategoryID: req.CategoryID,
		Amount:     req.Amount,
		Currency:   req.Currency,
		Note:       req.Note,
		SpentAt:    req.SpentAt,
	}
	if errRes := s.Repo.Update(ctx, e); errRes != nil {
		return nil, errRes
	}
	return s.Repo.GetByID(ctx, e.ID, uCtx.UserID)
}

// delete marks the expense as deleted. If not found, returns 404.
func (s *ExpenseServiceImpl) Delete(ctx context.Context, uCtx *share.UserContext, id int64) *responses.ErrorResponse {
	return s.Repo.Delete(ctx, id, uCtx.UserID)
}

// list returns one page if user's expenses for a month
func (s *ExpenseServiceImpl) List(ctx context.Context, uCtx *share.UserContext, req *expenseListRequest) (*ExpensePage, *responses.ErrorResponse) {
	from, to, err := monthRange(req.Month, s.loc)
	if err != nil {
		return nil, responses.NewErrorResponse("invalid_request", err)
	}

	var cur *cursor.Cursor
	if req.Cursor != "" {
		if cur, err = cursor.Decode(req.Cursor); err != nil {
			return nil, responses.NewErrorResponse("invalid_cursor", err)
		}
	}

	limit := req.Limit
	if limit == 0 {
		limit = defaultPageSize
	}

	var categoryID *int64
	if req.CategoryID > 0 {
		categoryID = &req.CategoryID
	}

	items, errRes := s.Repo.List(ctx, ExpenseFilter{
		UserId:     uCtx.UserID,
		From:       from,
		To:         to,
		CategoryID: categoryID,
		Cursor:     cur,
		Limit:      limit + 1, // one extra to know if there's a next page
	})

	if errRes != nil {
		return nil, errRes
	}

	page := &ExpensePage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		next := cursor.Encode(last.SpentAt, last.ID)
		page.NextCursor = &next
		page.HasMore = true
	}
	return page, nil
}

// monthRange return first moment of the month, first moment of the next month. empty month means the current month
func monthRange(month string, loc *time.Location) (time.Time, time.Time, error) {
	var start time.Time
	if month == "" {
		now := time.Now().In(loc)
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	} else {
		t, err := time.ParseInLocation("2006-01", month, loc)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		start = t
	}
	return start, start.AddDate(0, 1, 0), nil
}
