package category

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"jomnay-api/pkg/utils"
)

// Category is a row in tbl_categories.
type Category struct {
	ID        int64      `json:"id" db:"id"`
	UserID    int64      `json:"-" db:"user_id"`
	Name      string     `json:"name" db:"name"`
	Icon      *string    `json:"icon" db:"icon"`
	Color     *string    `json:"color" db:"color"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"-" db:"deleted_at"`
}

// CategoryRequest is the body for create and update.
type CategoryRequest struct {
	Name  string  `json:"name" validate:"required,min=1,max=50"`
	Icon  *string `json:"icon" validate:"omitempty,max=50"`
	Color *string `json:"color" validate:"omitempty,hexcolor,len=7"` // e.g. #FF8800
}

func (r *CategoryRequest) bind(c fiber.Ctx, v *utils.Validator) error {
	if err := c.Bind().Body(r); err != nil {
		return err
	}
	r.Name = strings.TrimSpace(r.Name)
	return v.Validate(r)
}
