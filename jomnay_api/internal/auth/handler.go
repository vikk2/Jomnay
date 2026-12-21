package auth

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/middleware"
	"jomnay-api/pkg/translate"
	"jomnay-api/pkg/utils"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type AuthHandler struct {
	Service   AuthService
	validator *utils.Validator
}

func NewAuthHandler(db *sqlx.DB) *AuthHandler {
	return &AuthHandler{
		Service:   NewAuthServiceImpl(db),
		validator: utils.NewValidator(),
	}
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	req := new(RegisterRequest)
	if err := req.bind(c, h.validator); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.NewResponseError(translate.Translate(c, "invalid_request"), constants.InvalidRequest, err))
	}

	req.Lang = c.Get("Accept-Language")

	user, errRes := h.Service.Register(c.Context(), req)
	if errRes != nil {
		log.Printf("register: %v", errRes)
		return c.Status(errRes.Status).JSON(response.NewResponseError(translate.Translate(c, errRes.MessageID), constants.RegisterFailed, nil))
	}

	return c.Status(fiber.StatusCreated).JSON(response.NewResponse(translate.Translate(c, "register_success"), constants.RegisterSuccess, user))
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	req := new(LoginRequest)
	if err := req.bind(c, h.validator); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.NewResponseError(translate.Translate(c, "invalid_request"), constants.InvalidRequest, err))
	}

	user, errRes := h.Service.Login(c.Context(), req)
	if errRes != nil {
		log.Printf("login: %v", errRes)
		return c.Status(errRes.Status).JSON(response.NewResponseError(translate.Translate(c, errRes.MessageID), constants.LoginFailed, nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "login_success"), constants.LoginSuccess, user))
}

func (h *AuthHandler) Me(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.NewResponseError(translate.Translate(c, "unauthorized"), constants.Unauthorized, nil))
	}

	user, errRes := h.Service.Me(c.Context(), uCtx)
	if errRes != nil {
		log.Printf("Me: %v", errRes)
		return c.Status(errRes.Status).JSON(response.NewResponseError(translate.Translate(c, errRes.MessageID), constants.GetMeFailed, nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "get_me_success"), constants.GetMeSuccess, user))
}
