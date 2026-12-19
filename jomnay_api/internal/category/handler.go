package category

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/middleware"
	"jomnay-api/pkg/translate"
	"jomnay-api/pkg/utils"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type CategoryHandler struct {
	Service   CategoryService
	validator *utils.Validator
}

func NewCategoryHandler(db *sqlx.DB) *CategoryHandler {
	return &CategoryHandler{
		Service:   NewCategoryServiceImpl(db),
		validator: utils.NewValidator(),
	}
}

// list
func (h *CategoryHandler) List(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	categories, errRes := h.Service.List(c.Context(), uCtx)
	if errRes != nil {
		log.Printf("list categories: %v", errRes)
		return fail(c, errRes.Status, errRes.MessageID, constants.GetCategoriesFailed, nil)
	}
	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "get_categories_success"), constants.GetCategoriesSuccess, categories))
}

// create
func (h *CategoryHandler) Create(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	req := new(CategoryRequest)
	if err := req.bind(c, h.validator); err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	cat, errRes := h.Service.Create(c.Context(), uCtx, req)
	if errRes != nil {
		log.Printf("create categories: %v", errRes)
		return fail(c, errRes.Status, errRes.MessageID, constants.CreateCategoryFailed, nil)
	}
	return c.Status(fiber.StatusCreated).JSON(response.NewResponse(translate.Translate(c, "create_category_success"), constants.CreateCategorySuccess, cat))
}

// update
func (h *CategoryHandler) Update(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	id, err := parseID(c)
	if err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid_id", constants.InvalidID, err)
	}

	req := new(CategoryRequest)
	if err := req.bind(c, h.validator); err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	cat, errRes := h.Service.Update(c.Context(), uCtx, id, req)
	if errRes != nil {
		log.Printf("update category: %v", errRes)
		return fail(c, errRes.Status, errRes.MessageID, constants.UpdateCategoryFailed, nil)
	}
	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "update_category_success"), constants.UpdateCategorySuccess, cat))
}

// delete
func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	id, err := parseID(c)
	if err != nil {
		return fail(c, fiber.StatusBadRequest, "invalid_id", constants.InvalidID, err)
	}

	errRes := h.Service.Delete(c.Context(), uCtx, id)
	if errRes != nil {
		log.Printf("delete category: %v", errRes)
		return fail(c, errRes.Status, errRes.MessageID, constants.DeleteCategoryFailed, nil)
	}
	return c.Status(fiber.StatusOK).JSON(response.NewResponse(translate.Translate(c, "delete_category_success"), constants.DeleteCategorySuccess, nil))
}

// parseID reads :id from the URL.
func parseID(c fiber.Ctx) (int64, error) {
	return strconv.ParseInt(c.Params("id"), 10, 64)
}

// fail sends a translated error reply.
func fail(c fiber.Ctx, status int, messageID string, code int, detail error) error {
	return c.Status(status).JSON(response.NewResponseError(translate.Translate(c, messageID), code, detail))
}
