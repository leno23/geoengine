package server

import (
	"context"
	"net/http"
	"time"
)

type Drainer struct {
	server  *http.Server
	timeout time.Duration
}

func NewDrainer(server *http.Server, timeout time.Duration) *Drainer {
	return &Drainer{server: server, timeout: timeout}
}

func (d *Drainer) Drain() error {
	ctx, cancel := context.WithTimeout(context.Background(), d.timeout)
	defer cancel()

	d.server.SetKeepAlivesEnabled(false)
	return d.server.Shutdown(ctx)
}
