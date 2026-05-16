package retry

import (
	"context"
	"math"
	"math/rand"
	"time"
)

type Config struct {
	MaxAttempts int
	Backoff     time.Duration
	MaxBackoff  time.Duration
	Jitter      bool
}

func DefaultConfig() Config {
	return Config{
		MaxAttempts: 3,
		Backoff:     100 * time.Millisecond,
		MaxBackoff:  5 * time.Second,
		Jitter:      true,
	}
}

func WithRetry(ctx context.Context, cfg Config, fn func(context.Context) error) error {
	var lastErr error

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(float64(cfg.Backoff) * math.Pow(2, float64(attempt-1)))
			if backoff > cfg.MaxBackoff {
				backoff = cfg.MaxBackoff
			}
			if cfg.Jitter {
				backoff = backoff/2 + time.Duration(rand.Int63n(int64(backoff/2)))
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		if err := fn(ctx); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}

	return lastErr
}
