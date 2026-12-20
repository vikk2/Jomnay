package handler

import (
	"jomnay-api/internal/auth"
	"jomnay-api/internal/category"
	"jomnay-api/internal/expense"
	"jomnay-api/internal/rate"
	"jomnay-api/internal/summary"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	goredis "github.com/redis/go-redis/v9"
)

// NewServiceHandler registers every module's routes
func NewServiceHandler(app *fiber.App, db *sqlx.DB, rds *goredis.Client) {
	// public routes
	auth.NewAuthRoute(app, db)

	// protected routes com after the JWT middleware
	category.NewCategoryRoute(app, db)
	expense.NewExpenseRoute(app, db)
	summary.NewSummaryRoute(app, db)
	rate.NewRateRoute(app, rds)
}
