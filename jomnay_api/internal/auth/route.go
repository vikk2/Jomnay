package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

func NewAuthRoute(app *fiber.App, db *sqlx.DB) {
	h := NewAuthHandler(db)

	auth := app.Group("/api/v1/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
}
