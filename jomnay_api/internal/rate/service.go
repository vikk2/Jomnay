package rate

import (
	"context"
	"log"
	"net/http"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"jomnay-api/pkg/responses"
)

const (
	freshKey = "rate:usd_khr"      // expires, so we refresh regularly
	lastKey  = "rate:usd_khr:last" // never expires: the fallback if the provider is down
	freshTTL = 6 * time.Hour
)

type RateService interface {
	Get(ctx context.Context, req *RateRequest) (*Rate, *responses.ErrorResponse)
}

type RateServiceImpl struct {
	Cache    RateCache
	Provider RateProvider
}

func NewRateServiceImpl(rds *goredis.Client) *RateServiceImpl {
	return &RateServiceImpl{Cache: NewRateCacheImpl(rds), Provider: NewERAPIProvider()}
}

// Get returns the rate in the requested direction.
func (s *RateServiceImpl) Get(ctx context.Context, req *RateRequest) (*Rate, *responses.ErrorResponse) {
	cr, stale, errRes := s.khrPerUSD(ctx)
	if errRes != nil {
		return nil, errRes
	}

	rate := cr.KHRPerUSD // USD → KHR
	if req.From == "KHR" {
		rate = 1 / cr.KHRPerUSD // KHR → USD
	}

	return &Rate{From: req.From, To: req.To, Rate: rate, UpdatedAt: cr.UpdatedAt, Stale: stale}, nil
}

// khrPerUSD: fresh cache → provider → last known rate. The bool reports a stale result.
func (s *RateServiceImpl) khrPerUSD(ctx context.Context) (*cachedRate, bool, *responses.ErrorResponse) {
	// 1. fresh cache
	cr, err := s.Cache.Get(ctx, freshKey)
	if err != nil {
		log.Printf("rate cache get: %v", err) // Redis problem: carry on without the cache
	}
	if cr != nil {
		return cr, false, nil
	}

	// 2. provider
	cr, err = s.Provider.KHRPerUSD(ctx)
	if err == nil {
		if err := s.Cache.Set(ctx, freshKey, cr, freshTTL); err != nil {
			log.Printf("rate cache set: %v", err)
		}
		if err := s.Cache.Set(ctx, lastKey, cr, 0); err != nil {
			log.Printf("rate cache set last: %v", err)
		}
		return cr, false, nil
	}
	log.Printf("rate provider: %v", err)

	// 3. last known rate
	last, cacheErr := s.Cache.Get(ctx, lastKey)
	if cacheErr == nil && last != nil {
		return last, true, nil
	}

	return nil, false, responses.NewErrorResponse("rate_unavailable", err).WithStatus(http.StatusServiceUnavailable)
}
