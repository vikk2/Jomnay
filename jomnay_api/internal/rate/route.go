package rate

import (
	"jomnay-api/pkg/middleware"

	"github.com/gofiber/fiber/v3"
	goredis "github.com/redis/go-redis/v9"
)

func NewRateRoute(app *fiber.App, rds *goredis.Client) {
	h := NewRateHandler(rds)

	rates := app.Group("/api/v1/rates", middleware.JWT())
	rates.Get("/", h.Get)
}
