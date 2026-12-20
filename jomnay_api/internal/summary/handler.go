package summary

import (
	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/reply"
	"jomnay-api/pkg/middleware"
	"jomnay-api/pkg/utils"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
)

type SummaryHandler struct {
	Service   SummaryService
	validator *utils.Validator
}

func NewSummaryHandler(db *sqlx.DB) *SummaryHandler {
	return &SummaryHandler{Service: NewSummaryServiceImpl(db), validator: utils.NewValidator()}
}

func (h *SummaryHandler) Get(c fiber.Ctx) error {
	uCtx, ok := middleware.UserFromCtx(c)
	if !ok {
		return reply.Fail(c, fiber.StatusUnauthorized, "unauthorized", constants.Unauthorized, nil)
	}

	req := new(SummaryRequest)
	if err := req.bind(c, h.validator); err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	summary, errRes := h.Service.Get(c.Context(), uCtx, req)
	if errRes != nil {
		log.Printf("get summary: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.GetSummaryFailed, nil)
	}

	return reply.OK(c, fiber.StatusOK, "get_summary_success", constants.GetSummarySuccess, summary)
}
