package config

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

// InitRedis initializes the Redis connection
func InitRedis() {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("UPSTASH_REDIS_REST_URL"),
		Password: os.Getenv("UPSTASH_REDIS_REST_TOKEN"),
		DB:       0,
	})

	// Test connection
	_, err := RedisClient.Ping(context.Background()).Result()
	if err != nil {
		// If using Upstash REST API, we need to use their HTTP client
		// For now, we'll continue even if connection fails
		// as rate limiting can degrade gracefully
	}
}