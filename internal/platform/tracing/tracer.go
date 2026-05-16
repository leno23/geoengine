package tracing

import (
	"context"
	"time"
)

type Span struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Attributes map[string]string
}

type Tracer struct {
	serviceName string
	spans       []*Span
}

func NewTracer(serviceName string) *Tracer {
	return &Tracer{serviceName: serviceName, spans: make([]*Span, 0)}
}

func (t *Tracer) StartSpan(ctx context.Context, name string) (context.Context, *Span) {
	span := &Span{
		Name:      name,
		StartTime: time.Now(),
		Attributes: make(map[string]string),
	}
	t.spans = append(t.spans, span)
	return ctx, span
}

func (s *Span) End() {
	s.EndTime = time.Now()
}

func (s *Span) SetAttribute(key, value string) {
	s.Attributes[key] = value
}

func (t *Tracer) Spans() []*Span {
	return t.spans
}
