package router

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/translate"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func New() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "Jomnay API",
	})

	// global middleware: runs for every request
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "message": translate.Translate(c, "health_ok")})
	})

	app.Get("/demo", func(c fiber.Ctx) error {
		return c.JSON(response.NewResponse("ok", constants.TranslateSuccess, fiber.Map{"hello": "jomnay"}))
	})

	return app
}
