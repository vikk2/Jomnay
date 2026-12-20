package expense

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"jomnay-api/pkg/cursor"
	"jomnay-api/pkg/utils"
)

// Expense is a row in tbl_expenses, plus its category's display info.
type Expense struct {
	ID         int64      `json:"id" db:"id"`
	UserID     int64      `json:"-" db:"user_id"`
	CategoryID int64      `json:"category_id" db:"category_id"`
	Amount     int64      `json:"amount" db:"amount"` // cents (USD) or riel (KHR)
	Currency   string     `json:"currency" db:"currency"`
	Note       *string    `json:"note" db:"note"`
	SpentAt    time.Time  `json:"spent_at" db:"spent_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt  *time.Time `json:"-" db:"deleted_at"`

	// from the JOIN with tbl_categories, so the app can show name/icon/color
	CategoryName  string  `json:"category_name" db:"category_name"`
	CategoryIcon  *string `json:"category_icon" db:"category_icon"`
	CategoryColor *string `json:"category_color" db:"category_color"`
}

// ExpenseRequest is the body for create and update.
type ExpenseRequest struct {
	CategoryID int64     `json:"category_id" validate:"required,gt=0"`
	Amount     int64     `json:"amount" validate:"required,gt=0,lte=1000000000000"`
	Currency   string    `json:"currency" validate:"required,oneof=USD KHR"`
	Note       *string   `json:"note" validate:"omitempty,max=255"`
	SpentAt    time.Time `json:"spent_at" validate:"required"`
}

// expenseListRequest is the query string
type expenseListRequest struct {
	Month      string `query:"month" validate:"omitempty,datetime=2006-01"`
	CategoryID int64  `query:"category_id" validate:"omitempty,gt=0"`
	Cursor     string `query:"cursor" validate:"omitempty,max=200"`
	Limit      int    `query:"limit" validate:"omitempty,min=1,max=50"` // 0 = default 20
}

// expenseFilter is what the repo needs to run the list query
type ExpenseFilter struct {
	UserId     int64
	From, To   time.Time
	CategoryID *int64
	Cursor     *cursor.Cursor
	Limit      int
}

// ExpensePage is one page of results
type ExpensePage struct {
	Items      []Expense
	NextCursor *string
	HasMore    bool
}

func (r *expenseListRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Query(r); err != nil {
		return err
	}
	return v.Validate(r)
}

func (r *ExpenseRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(r); err != nil {
		return err
	}
	r.Currency = strings.ToUpper(strings.TrimSpace(r.Currency))
	if r.Note != nil {
		trimmed := strings.TrimSpace(*r.Note)
		r.Note = &trimmed
	}
	return v.Validate(r)
}
