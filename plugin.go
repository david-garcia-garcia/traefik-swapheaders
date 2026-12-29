package traefik_swapheaders

import (
	"context"
	"fmt"
	"net/http"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/interceptor"
	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/logger"
	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// Config defines the plugin configuration.
type Config struct {
	// OnRequest are the rules that run, in order, before the next handler is called.
	OnRequest []rules.Rule `json:"onRequest,omitempty"`
	// OnResponse are the rules that run, in order, before the response headers are sent.
	OnResponse []rules.Rule `json:"onResponse,omitempty"`

	// Logging configuration
	LogLevel  string `json:"logLevel,omitempty"`  // Log level: "debug", "info", "warn", "error"
	LogFormat string `json:"logFormat,omitempty"` // Log format: "json" or "text"

	// Unknown receives the options that do not exist, which Traefik would otherwise ignore.
	Unknown map[string]interface{} `json:"-" mapstructure:",remain"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		LogLevel:  "info",
		LogFormat: "text",
	}
}

// Plugin is the main plugin struct.
type Plugin struct {
	next       http.Handler
	onRequest  *rules.List
	onResponse *rules.List
}

// New creates a new plugin instance.
func New(ctx context.Context, next http.Handler, cfg *Config, name string) (http.Handler, error) {
	if next == nil {
		return nil, fmt.Errorf("%s: no next handler provided", name)
	}

	if cfg == nil {
		return nil, fmt.Errorf("%s: no config provided", name)
	}

	if len(cfg.Unknown) > 0 {
		return nil, fmt.Errorf("%s: unknown options: %s", name, rules.UnknownNames(cfg.Unknown))
	}

	log := logger.CreateLogger(ctx, name, cfg.LogLevel, cfg.LogFormat)

	onRequest, err := rules.Compile(rules.OnRequest, cfg.OnRequest, log)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	onResponse, err := rules.Compile(rules.OnResponse, cfg.OnResponse, log)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}

	for _, rule := range rules.ForgeableRules(onRequest, onResponse) {
		log.Warn("clients may forge the logged value - add an onRequest rule that deletes the same header from the request", "rule", rule)
	}
	if onRequest.Empty() && onResponse.Empty() {
		log.Warn("no rules configured - plugin will not change any headers")
	}

	return &Plugin{next: next, onRequest: onRequest, onResponse: onResponse}, nil
}

// ServeHTTP implements the http.Handler interface.
func (p *Plugin) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	if p.onRequest.Empty() && p.onResponse.Empty() {
		p.next.ServeHTTP(rw, req)
		return
	}
	interceptor.New(rw, req, p.onRequest, p.onResponse).ServeNext(p.next)
}
