package bus

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func (c *Client) EnsureGroup(ctx context.Context, stream, group string) error {
	err := c.RDB.XGroupCreateMkStream(ctx, stream, group, "$").Err()
	if err != nil {
		if strings.Contains(err.Error(), "BUSYGROUP") {
			return nil
		}
	}
	return err
}

func (c *Client) Add(ctx context.Context, stream string, values map[string]any) (string, error) {
	maxLen := int64(0)
	if v := strings.TrimSpace(os.Getenv("ADK_STREAM_MAXLEN")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			maxLen = n
		}
	}
	approx := strings.TrimSpace(os.Getenv("ADK_STREAM_EXACT_TRIM")) != "1"
	args := &redis.XAddArgs{Stream: stream, ID: "*", Values: values}
	if maxLen > 0 {
		args.MaxLen = maxLen
		args.Approx = approx
	}
	return c.RDB.XAdd(ctx, args).Result()
}

func (c *Client) ReadGroup(ctx context.Context, group, consumer string, streams []string, count int, block time.Duration) ([]redis.XStream, error) {
	args := &redis.XReadGroupArgs{Group: group, Consumer: consumer, Streams: streams, Count: int64(count), Block: block, NoAck: false}
	return c.RDB.XReadGroup(ctx, args).Result()
}

func (c *Client) Ack(ctx context.Context, stream, group string, ids ...string) error {
	return c.RDB.XAck(ctx, stream, group, ids...).Err()
}

func (c *Client) AutoClaim(ctx context.Context, stream, group, consumer string, minIdle time.Duration, start string, count int64) ([]redis.XMessage, string, error) {
	if start == "" {
		start = "0-0"
	}
	args := &redis.XAutoClaimArgs{Stream: stream, Group: group, Consumer: consumer, MinIdle: minIdle, Start: start, Count: count}
	return c.RDB.XAutoClaim(ctx, args).Result()
}
