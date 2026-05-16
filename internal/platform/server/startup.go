package server

import (
	"context"
	"fmt"
	"time"
)

type StartupCheck struct {
	Name    string
	Check   func(context.Context) error
	Timeout time.Duration
}

type StartupOrchestrator struct {
	checks []StartupCheck
}

func NewStartupOrchestrator() *StartupOrchestrator {
	return &StartupOrchestrator{}
}

func (so *StartupOrchestrator) AddCheck(name string, check func(context.Context) error, timeout time.Duration) {
	so.checks = append(so.checks, StartupCheck{
		Name:    name,
		Check:   check,
		Timeout: timeout,
	})
}

func (so *StartupOrchestrator) Run(ctx context.Context) error {
	for _, check := range so.checks {
		checkCtx, cancel := context.WithTimeout(ctx, check.Timeout)
		defer cancel()

		if err := check.Check(checkCtx); err != nil {
			return fmt.Errorf("startup check %q failed: %w", check.Name, err)
		}
	}
	return nil
}
