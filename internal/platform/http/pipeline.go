package http

import "net/http"

type Middleware func(http.Handler) http.Handler

type Pipeline struct {
	middlewares []Middleware
}

func NewPipeline() *Pipeline {
	return &Pipeline{}
}

func (p *Pipeline) Use(m Middleware) {
	p.middlewares = append(p.middlewares, m)
}

func (p *Pipeline) Then(final http.Handler) http.Handler {
	handler := final
	for i := len(p.middlewares) - 1; i >= 0; i-- {
		handler = p.middlewares[i](handler)
	}
	return handler
}
