package expense

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/middleware"
)

// NewExpenseRoute registers the expense routes. All of them need a token.
func NewExpenseRoute(app *fiber.App, db *sqlx.DB) {
	h := NewExpenseHandler(db)

	expenses := app.Group("/api/v1/expenses", middleware.JWT())
	expenses.Post("/", h.Create)
	expenses.Get("/:id", h.Get)
	expenses.Put("/:id", h.Update)
	expenses.Delete("/:id", h.Delete)
	expenses.Get("/", h.List)
}
