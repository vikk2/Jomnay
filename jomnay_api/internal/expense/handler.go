package expense

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"

	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/reply"
	"jomnay-api/pkg/http/response"
	"jomnay-api/pkg/middleware"
	"jomnay-api/pkg/translate"
	"jomnay-api/pkg/utils"
)

type ExpenseHandler struct {
	Service   ExpenseService
	validator *utils.Validator
}

func NewExpenseHandler(db *sqlx.DB) *ExpenseHandler {
	return &ExpenseHandler{Service: NewExpenseServiceImpl(db), validator: utils.NewValidator()}
}

// Create handles POST /api/v1/expenses.
func (h *ExpenseHandler) Create(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	req := new(ExpenseRequest)
	if err := req.bind(c, h.validator); err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	e, errRes := h.Service.Create(c.Context(), uCtx, req)
	if errRes != nil {
		log.Printf("create expense: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.CreateExpenseFailed, nil)
	}
	return reply.OK(c, fiber.StatusCreated, "create_expense_success", constants.CreateExpenseSuccess, e)
}

// Get handles GET /api/v1/expenses/:id.
func (h *ExpenseHandler) Get(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	id, err := reply.ParseID(c)
	if err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_id", constants.InvalidID, nil)
	}

	e, errRes := h.Service.Get(c.Context(), uCtx, id)
	if errRes != nil {
		log.Printf("get expense: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.GetExpenseFailed, nil)
	}
	return reply.OK(c, fiber.StatusOK, "get_expense_success", constants.GetExpenseSuccess, e)
}

// update
func (h *ExpenseHandler) Update(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	id, err := reply.ParseID(c)
	if err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_id", constants.InvalidID, nil)
	}

	req := new(ExpenseRequest)
	if err := req.bind(c, h.validator); err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	expense, errRes := h.Service.Update(c.Context(), uCtx, id, req)
	if errRes != nil {
		log.Printf("update expense: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.UpdateExpenseFailed, nil)
	}
	return reply.OK(c, fiber.StatusOK, "update_expense_success", constants.UpdateExpenseSuccess, expense)
}

// delete
func (h *ExpenseHandler) Delete(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	id, err := reply.ParseID(c)
	if err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_id", constants.InvalidID, nil)
	}

	errRes := h.Service.Delete(c.Context(), uCtx, id)
	if errRes != nil {
		log.Printf("delete expense: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.DeleteExpenseFailed, nil)
	}
	return reply.OK(c, fiber.StatusOK, "delete_expense_success", constants.DeleteExpenseSuccess, nil)
}

// List handles GET /api/v1/expenses.
func (h *ExpenseHandler) List(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	req := new(expenseListRequest)
	if err := req.bind(c, h.validator); err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	page, errRes := h.Service.List(c.Context(), uCtx, req)
	if errRes != nil {
		log.Printf("list expenses: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.GetExpensesFailed, nil)
	}

	return c.JSON(response.NewCursorResponse(translate.Translate(c, "get_expenses_success"), constants.GetExpensesSuccess, page.Items, page.NextCursor, page.HasMore))
}
