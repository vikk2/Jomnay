package translate

import (
	"jomnay-api/pkg/i18n"

	"github.com/gofiber/fiber/v3"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
)

func TranslateWithError(c fiber.Ctx, id string) (string, error) {
	localizer := goi18n.NewLocalizer(i18n.Bundle(), c.Get("Accept-Language"))
	return localizer.Localize(&goi18n.LocalizeConfig{MessageID: id})
}

// translate is like TranslateWithError but returns the id itself if the key is missing
func Translate(c fiber.Ctx, id string) string {
	msg, err := TranslateWithError(c, id)
	if err != nil {
		return id
	}
	return msg
}
