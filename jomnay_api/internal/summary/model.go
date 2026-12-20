package summary

import (
	"jomnay-api/pkg/utils"

	"github.com/gofiber/fiber/v3"
)

// SummaryRequest is the query string of GET /api/v1/summary.
type SummaryRequest struct {
	Month string `query:"month" validate:"omitempty,datetime=2006-01"`
}

func (r *SummaryRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Query(r); err != nil {
		return err
	}
	return v.Validate(r)
}

// CategoryTotal is one category's spending in one currency.
type CategoryTotal struct {
	CategoryID    int64   `json:"category_id" db:"category_id"`
	CategoryName  string  `json:"category_name" db:"category_name"`
	CategoryIcon  *string `json:"category_icon" db:"category_icon"`
	CategoryColor *string `json:"category_color" db:"category_color"`
	Currency      string  `json:"currency" db:"currency"`
	Amount        int64   `json:"amount" db:"amount"`
	Count         int64   `json:"count" db:"count"`
}

// CurrencyTotal is the month's total for one currency.
type CurrencyTotal struct {
	Currency string `json:"currency"`
	Amount   int64  `json:"amount"`
	Count    int64  `json:"count"`
}

// Summary is the response body.
type Summary struct {
	Month      string          `json:"month"`
	Totals     []CurrencyTotal `json:"totals"`
	ByCategory []CategoryTotal `json:"by_category"`
}
