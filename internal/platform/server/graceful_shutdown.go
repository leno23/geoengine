package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type GracefulShutdown struct {
	server      *http.Server
	drainPeriod time.Duration
}

func NewGracefulShutdown(server *http.Server, drainPeriod time.Duration) *GracefulShutdown {
	return &GracefulShutdown{
		server:      server,
		drainPeriod: drainPeriod,
	}
}

func (gs *GracefulShutdown) Start() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan

	ctx, cancel := context.WithTimeout(context.Background(), gs.drainPeriod)
	defer cancel()

	if err := gs.server.Shutdown(ctx); err != nil {
		gs.server.Close()
	}
}
