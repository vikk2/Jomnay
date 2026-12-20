package summary

import (
	"jomnay-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

func NewSummaryRoute(app *fiber.App, db *sqlx.DB) {
	h := NewSummaryHandler(db)

	summary := app.Group("/api/v1/summary", middleware.JWT())
	summary.Get("/", h.Get)
}
