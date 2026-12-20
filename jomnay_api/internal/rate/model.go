package rate

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"jomnay-api/pkg/utils"
)

// Rate is the response: 1 From = Rate To.
type Rate struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Rate      float64   `json:"rate"`
	UpdatedAt time.Time `json:"updated_at"` // when the provider last updated it
	Stale     bool      `json:"stale"`      // true = provider is down, this is the last known rate
}

// RateRequest is the query string of GET /api/v1/rates.
type RateRequest struct {
	From string `query:"from" validate:"required,oneof=USD KHR"`
	To   string `query:"to" validate:"required,oneof=USD KHR,nefield=From"`
}

func (r *RateRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Query(r); err != nil {
		return err
	}
	r.From = strings.ToUpper(r.From)
	r.To = strings.ToUpper(r.To)
	return v.Validate(r)
}

// cachedRate is what we store in Redis.
type cachedRate struct {
	KHRPerUSD float64   `json:"khr_per_usd"`
	UpdatedAt time.Time `json:"updated_at"`
}
