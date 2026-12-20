package redis

import (
	"context"
	"log"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"jomnay-api/pkg/utils"
)

// NewRedisClient connects to Redis and checks it with PING.
func NewRedisClient() *goredis.Client {
	db, _ := strconv.Atoi(utils.GetEnv("REDIS_DB", "0"))

	rds := goredis.NewClient(&goredis.Options{
		Addr:     utils.GetEnv("REDIS_ADDR", "localhost:6379"),
		Password: utils.GetEnv("REDIS_PASSWORD", ""),
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rds.Ping(ctx).Err(); err != nil {
		log.Fatalf("connect redis: %v", err)
	}

	log.Println("redis connected")
	return rds
}
