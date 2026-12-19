package middleware

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/share"
	"jomnay-api/pkg/token"
	"jomnay-api/pkg/translate"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// jwt checks the "Authorization: Bearer <token>" header
// on success it store the user in c.Locals and continues
func JWT() fiber.Handler {
	return func(c fiber.Ctx) error {
		tokenString, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Bearer ")
		if !ok || tokenString == "" {
			return unauthorized(c)
		}

		claims, err := token.Parse(tokenString)
		if err != nil {
			return unauthorized(c)
		}

		c.Locals(share.UserContextKey, share.UserContext{
			UserID: claims.UserID,
			Email:  claims.Email,
		})
		return c.Next()
	}
}

func UserFromCtx(c fiber.Ctx) (*share.UserContext, bool) {
	uCtx, ok := c.Locals(share.UserContextKey).(share.UserContext)
	if !ok {
		return nil, false
	}
	return &uCtx, true
}

func unauthorized(c fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(response.NewResponseError(translate.Translate(c, "unauthorized"), constants.Unauthorized, nil))
}
