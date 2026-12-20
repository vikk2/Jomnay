package reply

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/translate"
)

// Fail sends a translated error reply.
func Fail(c fiber.Ctx, status int, messageID string, code int, detail error) error {
	return c.Status(status).JSON(response.NewResponseError(translate.Translate(c, messageID), code, detail))
}

// OK sends a translated success reply.
func OK(c fiber.Ctx, status int, messageID string, code int, data any) error {
	return c.Status(status).JSON(response.NewResponse(translate.Translate(c, messageID), code, data))
}

// ParseID reads the :id path parameter as an int64.
func ParseID(c fiber.Ctx) (int64, error) {
	return strconv.ParseInt(c.Params("id"), 10, 64)
}
