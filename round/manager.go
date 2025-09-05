package round

import (
    "context"
    "errors"
    "time"

    "github.com/redis/go-redis/v9"
)

const (
    KeyRoundID    = "adk:round:id"
    ChanRoundEvts = "adk:round:events"
)

type Manager struct {
    rdb     *redis.Client
    key     string
    channel string
}

func NewManager(rdb *redis.Client) *Manager { return &Manager{ rdb: rdb, key: KeyRoundID, channel: ChanRoundEvts } }

func (m *Manager) Get(ctx context.Context) (string, error) {
    v, err := m.rdb.Get(ctx, m.key).Result()
    if errors.Is(err, redis.Nil) { return "", nil }
    return v, err
}

func (m *Manager) Set(ctx context.Context, id string) error {
    if err := m.rdb.Set(ctx, m.key, id, 0).Err(); err != nil { return err }
    return m.rdb.Publish(ctx, m.channel, id).Err()
}

func (m *Manager) Subscribe(ctx context.Context) (<-chan string, error) {
    sub := m.rdb.Subscribe(ctx, m.channel)
    if _, err := sub.Receive(ctx); err != nil { return nil, err }
    chRedis := sub.Channel()
    out := make(chan string, 8)
    go func() {
        defer close(out); defer sub.Close()
        if cur, err := m.Get(ctx); err == nil && cur != "" { select { case out <- cur: default: } }
        for {
            select {
            case msg := <-chRedis:
                if msg == nil { time.Sleep(50*time.Millisecond); continue }
                select { case out <- msg.Payload: case <-ctx.Done(): return }
            case <-ctx.Done(): return
            }
        }
    }()
    return out, nil
}


