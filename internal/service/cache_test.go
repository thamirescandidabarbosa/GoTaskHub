package service

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/example/gotaskhub/internal/domain"
)

func TestTaskCache_SetGetInvalidate(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	client := redis.NewClient(&redis.Options{Addr: addr, DB: 15})
	require.NoError(t, client.Ping(context.Background()).Err())
	cache := NewTaskCache(client)
	userID := uint(42)
	tasks := []domain.Task{{ID: 1, UserID: userID, Title: "t1"}}
	require.NoError(t, cache.SetTasks(userID, tasks))
	got, err := cache.GetTasks(userID)
	require.NoError(t, err)
	require.Equal(t, tasks, got)
	cache.Invalidate(userID)
	_, err = cache.GetTasks(userID)
	require.Error(t, err)
	_ = client.FlushDB(context.Background()).Err()
}
