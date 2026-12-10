package auth

import (
	"jomnay-api/pkg/utils"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// User is a row in tbl_users
type User struct {
	ID int64 `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	Email string `json:"email" db:"name"`
	PasswordHash string `json:"-" db:"password_hash"` // never sent to clients
	DefaultCurrency string `json:"default_currency" db:"default_currency"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"-" db:"deleted_at"` // pointer: can be null
}

type RegisterRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	DefaultCurrency string `json:"default_currency" validate:"omitempty,oneof=USD KHR"`
}

func (r *RegisterRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(r); err != nil {
		return err
	}

	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if r.DefaultCurrency == "" {
		r.DefaultCurrency = "USD"
	}

	return v.Validate(r)
}