package grpc

import (
	"context"
)

type StreamServer struct {
	UnimplementedStreamServer
}

func (s *StreamServer) WatchEntities(req *WatchRequest, stream EntityStreamServer) error {
	ctx := stream.Context()

	ticker := NewEntityTicker(req.Filter)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case event := <-ticker.Events():
			if err := stream.Send(event); err != nil {
				return err
			}
		}
	}
}

type EntityTicker struct {
	events chan *EntityEvent
	done   chan struct{}
}

func NewEntityTicker(filter string) *EntityTicker {
	return &EntityTicker{
		events: make(chan *EntityEvent, 100),
		done:   make(chan struct{}),
	}
}

func (et *EntityTicker) Events() <-chan *EntityEvent {
	return et.events
}

func (et *EntityTicker) Stop() {
	close(et.done)
}
