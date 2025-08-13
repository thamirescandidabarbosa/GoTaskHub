package repository

import (
	"context"
	"github.com/redis/go-redis/v9"
)

func NewRedisClient(addr, password string, db int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
}

func PingRedis(c *redis.Client) error {
	ctx := context.Background()
	return c.Ping(ctx).Err()
}
