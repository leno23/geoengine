package coordinator

import (
	"context"
	"time"
)

type Coordinator struct {
	timeout time.Duration
}

func NewCoordinator(timeout time.Duration) *Coordinator {
	return &Coordinator{timeout: timeout}
}

func (c *Coordinator) Execute(ctx context.Context, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resultCh := make(chan error, 1)
	go func() {
		resultCh <- fn(ctx)
	}()

	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
