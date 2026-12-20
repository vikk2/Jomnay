package rate

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RateCache stores rates in Redis.
type RateCache interface {
	Get(ctx context.Context, key string) (*cachedRate, error) // (nil, nil) when the key doesn't exist
	Set(ctx context.Context, key string, r *cachedRate, ttl time.Duration) error
}

type RateCacheImpl struct {
	rds *goredis.Client
}

func NewRateCacheImpl(rds *goredis.Client) *RateCacheImpl {
	return &RateCacheImpl{rds: rds}
}

func (c *RateCacheImpl) Get(ctx context.Context, key string) (*cachedRate, error) {
	data, err := c.rds.Get(ctx, key).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, nil // not in cache: a normal "miss", not an error
	}
	if err != nil {
		return nil, err
	}

	var cr cachedRate
	if err := json.Unmarshal(data, &cr); err != nil {
		return nil, err
	}
	return &cr, nil
}

// Set saves the rate as JSON. ttl 0 means it never expires.
func (c *RateCacheImpl) Set(ctx context.Context, key string, r *cachedRate, ttl time.Duration) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return c.rds.Set(ctx, key, data, ttl).Err()
}
