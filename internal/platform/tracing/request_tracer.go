package tracing

import (
	"context"
	"fmt"
	"time"
)

type TraceContext struct {
	TraceID   string
	SpanID    string
	ParentID  string
	StartTime time.Time
}

func NewTraceContext(traceID, spanID string) *TraceContext {
	return &TraceContext{
		TraceID:   traceID,
		SpanID:    spanID,
		StartTime: time.Now(),
	}
}

func (tc *TraceContext) Duration() time.Duration {
	return time.Since(tc.StartTime)
}

func (tc *TraceContext) String() string {
	return fmt.Sprintf("trace=%s span=%s duration=%s", tc.TraceID, tc.SpanID, tc.Duration())
}

type TraceKey struct{}

func WithTraceContext(ctx context.Context, tc *TraceContext) context.Context {
	return context.WithValue(ctx, TraceKey{}, tc)
}

func FromContext(ctx context.Context) (*TraceContext, bool) {
	tc, ok := ctx.Value(TraceKey{}).(*TraceContext)
	return tc, ok
}
