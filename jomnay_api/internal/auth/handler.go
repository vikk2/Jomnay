package auth

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/response"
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
		return c.Status(fiber.StatusBadRequest).JSON(response.NewResponse(translate.Translate(c, "invalid_request"), constants.InvalidRequest, err))
	}

	user, errRes := h.Service.Login(c.Context(), req)
	if errRes != nil {
		log.Printf("login: %v", errRes)
		return c.Status(errRes.Status).JSON(response.NewResponseError(translate.Translate(c, errRes.MessageID), constants.LoginFailed, nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "login_success"), constants.LoginSuccess, user))
}
