package traefik_swapheaders

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"log/slog"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/interceptor"
	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/logger"
)

// Config defines the plugin configuration.
type Config struct {
	// ResponseHeaderToRequestRegex is a regular expression to match response header names
	// that should be moved from response to request headers.
	// Headers matching this regex will:
	// 1. Be moved to request headers (so they appear in access logs)
	// 2. Be removed from the response (so they're not sent to clients)
	ResponseHeaderToRequestRegex string `json:"responseHeaderToRequestRegex,omitempty"`

	// RemoveMatchingRequestHeaders removes the incoming request headers whose name matches
	// ResponseHeaderToRequestRegex before calling the next handler, even if the response
	// ends up without any matching header. Otherwise clients could forge the values that
	// appear in the access logs. Enabled by default.
	RemoveMatchingRequestHeaders bool `json:"removeMatchingRequestHeaders,omitempty"`

	// Logging configuration
	LogLevel  string `json:"logLevel,omitempty"`  // Log level: "debug", "info", "warn", "error"
	LogFormat string `json:"logFormat,omitempty"` // Log format: "json" or "text"

	// Debug configuration
	// If a request contains DebugRequestHeader with DebugRequestHeaderValue,
	// matching headers will NOT be removed from the response (for browser inspection)
	DebugRequestHeader      string `json:"debugRequestHeader,omitempty"`      // Request header name to check for debug mode
	DebugRequestHeaderValue string `json:"debugRequestHeaderValue,omitempty"` // Request header value that enables debug mode
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		RemoveMatchingRequestHeaders: true,
		LogLevel:                     "info",
		LogFormat:                    "text",
	}
}

// Plugin is the main plugin struct.
type Plugin struct {
	next                http.Handler
	name                string
	responseHeaderRegex *regexp.Regexp
	logger              *slog.Logger
	config              *Config
}

// New creates a new plugin instance.
func New(ctx context.Context, next http.Handler, cfg *Config, name string) (http.Handler, error) {
	if next == nil {
		return nil, fmt.Errorf("%s: no next handler provided", name)
	}

	if cfg == nil {
		return nil, fmt.Errorf("%s: no config provided", name)
	}

	// Create logger
	log := logger.CreateLogger(ctx, name, cfg.LogLevel, cfg.LogFormat)

	// Compile response header regex if provided
	// Use case-insensitive flag to avoid ToLower() calls per request
	var responseHeaderRegex *regexp.Regexp
	if cfg.ResponseHeaderToRequestRegex != "" {
		var err error
		responseHeaderRegex, err = regexp.Compile("(?i)" + cfg.ResponseHeaderToRequestRegex)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid responseHeaderToRequestRegex pattern %q: %w", name, cfg.ResponseHeaderToRequestRegex, err)
		}
		log.Debug("compiled responseHeaderToRequestRegex", "pattern", cfg.ResponseHeaderToRequestRegex)
	} else {
		log.Warn("responseHeaderToRequestRegex not configured - plugin will not intercept any headers")
	}

	plugin := &Plugin{
		next:                next,
		name:                name,
		responseHeaderRegex: responseHeaderRegex,
		logger:              log,
		config:              cfg,
	}

	return plugin, nil
}

// ServeHTTP implements the http.Handler interface.
func (p *Plugin) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	// If response header interception is configured, wrap the response writer
	if p.responseHeaderRegex != nil {
		headerInterceptor := interceptor.NewResponseHeaderInterceptor(rw, req, p.responseHeaderRegex, p.logger, p.config.DebugRequestHeader, p.config.DebugRequestHeaderValue)
		// After creating the interceptor, which reads the debug header from the request, and
		// before ServeNext, which copies the headers for the next handler
		if p.config.RemoveMatchingRequestHeaders {
			p.removeMatchingRequestHeaders(req)
		}
		headerInterceptor.ServeNext(p.next)
	} else {
		p.next.ServeHTTP(rw, req)
	}
}

// removeMatchingRequestHeaders deletes the headers sent by the client that match the regex.
// Values are not logged because they are not trusted.
func (p *Plugin) removeMatchingRequestHeaders(req *http.Request) {
	for headerName := range req.Header {
		if p.responseHeaderRegex.MatchString(headerName) {
			delete(req.Header, headerName)
			p.logger.Debug("removed matching header from incoming request",
				"header", headerName,
				"path", req.URL.Path)
		}
	}
}
