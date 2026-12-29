// Package passthrough is a plugin that does nothing, to measure what any plugin costs in Traefik.
package passthrough

import (
	"context"
	"net/http"
)

// Config has no options.
type Config struct{}

// CreateConfig creates the default configuration.
func CreateConfig() *Config { return &Config{} }

type handler struct{ next http.Handler }

// New creates the middleware.
func New(_ context.Context, next http.Handler, _ *Config, _ string) (http.Handler, error) {
	return &handler{next: next}, nil
}

func (h *handler) ServeHTTP(rw http.ResponseWriter, req *http.Request) { h.next.ServeHTTP(rw, req) }
