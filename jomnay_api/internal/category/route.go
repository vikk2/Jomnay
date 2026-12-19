package category

import (
	"jomnay-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

func NewCategoryRoute(app *fiber.App, db *sqlx.DB) {
	h := NewCategoryHandler(db)

	categories := app.Group("/api/v1/categories", middleware.JWT())
	categories.Get("/", h.List)
	categories.Post("/", h.Create)
	categories.Put("/:id", h.Update)
	categories.Delete("/:id", h.Delete)
}
