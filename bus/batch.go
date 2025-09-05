package bus

import (
    "context"
    "time"

    "github.com/redis/go-redis/v9"
)

type BatchChecker struct{ client *Client }

func NewBatchChecker(client *Client) *BatchChecker { return &BatchChecker{client: client} }

func (b *BatchChecker) CheckStopKeys(ctx context.Context, keys []string) ([]bool, error) {
    if len(keys) == 0 { return []bool{}, nil }
    pipe := b.client.RDB.Pipeline()
    for _, k := range keys { pipe.Exists(ctx, k) }
    res, err := pipe.Exec(ctx); if err != nil { return nil, err }
    out := make([]bool, len(keys))
    for i, r := range res { if cmd, ok := r.(*redis.IntCmd); ok { out[i] = cmd.Val() > 0 } }
    return out, nil
}

func (b *BatchChecker) CheckCircuitBreakers(ctx context.Context, keys []string) ([]bool, error) {
    if len(keys) == 0 { return []bool{}, nil }
    pipe := b.client.RDB.Pipeline()
    for _, k := range keys { pipe.Exists(ctx, k) }
    res, err := pipe.Exec(ctx); if err != nil { return nil, err }
    out := make([]bool, len(keys))
    for i, r := range res { if cmd, ok := r.(*redis.IntCmd); ok { out[i] = cmd.Val() > 0 } }
    return out, nil
}

func (b *BatchChecker) IncrementCounters(ctx context.Context, keys []string, ttls []int64) error {
    if len(keys) == 0 { return nil }
    pipe := b.client.RDB.Pipeline()
    for i, k := range keys { pipe.Incr(ctx, k); if i < len(ttls) && ttls[i] > 0 { pipe.Expire(ctx, k, time.Duration(ttls[i])*time.Second) } }
    _, err := pipe.Exec(ctx); return err
}


