package retry

import (
    "context"
    "time"
)

type RetryableOperation func() error

// ExecuteWithRetry executes an operation with linear/backoff capping at 5s per step.
func ExecuteWithRetry(ctx context.Context, operation RetryableOperation, maxRetries int, baseDelay time.Duration) error {
    var lastErr error
    for attempt := 0; attempt <= maxRetries; attempt++ {
        if attempt > 0 {
            delay := time.Duration(attempt) * baseDelay
            if delay > 5*time.Second { delay = 5 * time.Second }
            select { case <-time.After(delay): case <-ctx.Done(): return ctx.Err() }
        }
        if err := operation(); err != nil { lastErr = err; if attempt == maxRetries { return err }; continue }
        return nil
    }
    return lastErr
}


