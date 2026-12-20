package rate

import (
	"log"

	"github.com/gofiber/fiber/v3"
	goredis "github.com/redis/go-redis/v9"

	"jomnay-api/pkg/constants"
	"jomnay-api/pkg/http/reply"
	"jomnay-api/pkg/utils"
)

type RateHandler struct {
	Service   RateService
	validator *utils.Validator
}

func NewRateHandler(rds *goredis.Client) *RateHandler {
	return &RateHandler{Service: NewRateServiceImpl(rds), validator: utils.NewValidator()}
}

// Get handles GET /api/v1/rates?from=USD&to=KHR.
// Rates are the same for every user, so there's no UserFromCtx here;
// the JWT middleware on the route still keeps it to logged-in users.
func (h *RateHandler) Get(c fiber.Ctx) error {
	req := new(RateRequest)
	if err := req.bind(c, h.validator); err != nil {
		return reply.Fail(c, fiber.StatusBadRequest, "invalid_request", constants.InvalidRequest, err)
	}

	rate, errRes := h.Service.Get(c.Context(), req)
	if errRes != nil {
		log.Printf("get rate: %v", errRes)
		return reply.Fail(c, errRes.Status, errRes.MessageID, constants.GetRateFailed, nil)
	}

	return reply.OK(c, fiber.StatusOK, "get_rate_success", constants.GetRateSuccess, rate)
}
