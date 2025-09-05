package bus

import (
	"context"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct{ RDB *redis.Client }

func NewFromEnv() (*Client, error) {
	addr := getenv("ADK_REDIS_ADDR", "127.0.0.1:6379")
	pwd := os.Getenv("ADK_REDIS_PASSWORD")
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: pwd, DB: 0, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, DialTimeout: 3 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return &Client{RDB: rdb}, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
