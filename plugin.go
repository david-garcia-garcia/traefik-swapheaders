package traefik_swapheaders

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"

	"log/slog"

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

	// ResponseHeaderToRequestRegex is a regular expression to match response header names
	// that should be moved from response to request headers.
	// Headers matching this regex will:
	// 1. Be moved to request headers (so they appear in access logs)
	// 2. Be removed from the response (so they're not sent to clients)
	// It is a shortcut for a delete rule and a move rule that run before the other ones.
	ResponseHeaderToRequestRegex string `json:"responseHeaderToRequestRegex,omitempty"`

	// RemoveMatchingRequestHeaders removes the incoming request headers whose name matches
	// ResponseHeaderToRequestRegex before calling the next handler, even if the response
	// ends up without any matching header. Otherwise clients could forge the values that
	// appear in the access logs. Enabled by default.
	RemoveMatchingRequestHeaders bool `json:"removeMatchingRequestHeaders,omitempty"`

	// Logging configuration
	LogLevel  string `json:"logLevel,omitempty"`  // Log level: "debug", "info", "warn", "error"
	LogFormat string `json:"logFormat,omitempty"` // Log format: "json" or "text"

	// Unknown receives the options that do not exist, which Traefik would otherwise ignore.
	Unknown map[string]interface{} `json:"-" mapstructure:",remain"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		RemoveMatchingRequestHeaders: true,
		LogLevel:                     "info",
		LogFormat:                    "text",
	}
}

// shortcutOption is the option that stands for a delete rule and a move rule.
const shortcutOption = "responseHeaderToRequestRegex"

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

	log := logger.CreateLogger(ctx, name, cfg.LogLevel, cfg.LogFormat)
	warnUnknownOptions(cfg, log)

	// Compiled here so that the error shows the pattern as it is configured
	if _, err := regexp.Compile("(?i)" + cfg.ResponseHeaderToRequestRegex); err != nil {
		return nil, fmt.Errorf("%s: invalid %s pattern %q: %w", name, shortcutOption, cfg.ResponseHeaderToRequestRegex, err)
	}

	shortcutOnRequest, shortcutOnResponse := shortcutRules(cfg)
	onRequest, err := rules.Compile(rules.OnRequest, shortcutOnRequest, cfg.OnRequest, log)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	onResponse, err := rules.Compile(rules.OnResponse, shortcutOnResponse, cfg.OnResponse, log)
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

// shortcutRules returns the rules that ResponseHeaderToRequestRegex stands for in each phase.
func shortcutRules(cfg *Config) (onRequest, onResponse rules.Shortcut) {
	onRequest.Option, onResponse.Option = shortcutOption, shortcutOption
	if cfg.ResponseHeaderToRequestRegex == "" {
		return onRequest, onResponse
	}

	if cfg.RemoveMatchingRequestHeaders {
		onRequest.Rules = []rules.Rule{{
			Action:      rules.ActionDelete,
			Target:      rules.SetRequest,
			HeaderRegex: cfg.ResponseHeaderToRequestRegex,
		}}
	}
	onResponse.Rules = []rules.Rule{{
		Action:      rules.ActionMove,
		From:        rules.SetResponse,
		To:          rules.SetRequest,
		HeaderRegex: cfg.ResponseHeaderToRequestRegex,
		Append:      true,
	}}
	return onRequest, onResponse
}

// warnUnknownOptions logs the options that do not exist. They are not an error because old
// configurations can still have options that were removed.
func warnUnknownOptions(cfg *Config, log *slog.Logger) {
	names := make([]string, 0, len(cfg.Unknown))
	for name := range cfg.Unknown {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		log.Warn("unknown option ignored", "option", name)
	}
}
