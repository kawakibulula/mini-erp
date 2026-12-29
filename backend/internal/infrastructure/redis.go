package infrastructure

import (
	"errors"

	"github.com/redis/go-redis/v9"
)

func OpenRedis(redisURL string) (*redis.Client, error) {
	if redisURL == "" {
		redisURL = "redis://127.0.0.1:6379/0"
	}
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, errors.New("REDIS_URL is invalid")
	}
	options.ContextTimeoutEnabled = true
	return redis.NewClient(options), nil
}
