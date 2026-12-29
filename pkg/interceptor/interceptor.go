package interceptor

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"

	"log/slog"
)

// ResponseHeaderInterceptor wraps http.ResponseWriter to intercept response headers
// and move matching headers from response to request (for logging purposes)
type ResponseHeaderInterceptor struct {
	http.ResponseWriter
	req                     *http.Request
	nextHeader              http.Header // copy of the request headers used by the next handler
	movedHeader             http.Header // response headers to add to the request
	headerRegex             *regexp.Regexp
	headersWritten          bool
	statusCode              int
	logger                  *slog.Logger
	debugRequestHeader      string
	debugRequestHeaderValue string
}

// NewResponseHeaderInterceptor creates a new response header interceptor.
func NewResponseHeaderInterceptor(rw http.ResponseWriter, req *http.Request, headerRegex *regexp.Regexp, logger *slog.Logger, debugRequestHeader, debugRequestHeaderValue string) *ResponseHeaderInterceptor {
	return &ResponseHeaderInterceptor{
		ResponseWriter:          rw,
		req:                     req,
		movedHeader:             make(http.Header),
		headerRegex:             headerRegex,
		logger:                  logger,
		debugRequestHeader:      debugRequestHeader,
		debugRequestHeaderValue: debugRequestHeaderValue,
	}
}

// ServeNext calls the next handler with its own copy of the request headers, and updates
// the original ones, which the access log reads, only after the handler has returned.
// The map must not be shared: Traefik's mirroring service keeps reading it from another
// goroutine, and a concurrent write would stop the whole process with a fatal error.
func (r *ResponseHeaderInterceptor) ServeNext(next http.Handler) {
	nextReq := r.req.WithContext(r.req.Context())
	nextReq.Header = r.req.Header.Clone()
	r.nextHeader = nextReq.Header

	// Deferred because the reverse proxy panics to abort a response, which is logged too
	defer r.updateRequestHeaders()
	next.ServeHTTP(r, nextReq)
}

// updateRequestHeaders applies to the original request the changes made by the next
// handlers, and adds the headers moved from the response.
func (r *ResponseHeaderInterceptor) updateRequestHeaders() {
	header := r.req.Header
	for name := range header {
		if _, ok := r.nextHeader[name]; !ok {
			delete(header, name)
		}
	}
	for name, values := range r.nextHeader {
		// Copied so that appending below cannot write to a slice shared with the next handlers
		header[name] = append([]string(nil), values...)
	}
	for name, values := range r.movedHeader {
		header[name] = append(header[name], values...)
	}
}

// Header returns the header map that will be sent by WriteHeader.
func (r *ResponseHeaderInterceptor) Header() http.Header {
	return r.ResponseWriter.Header()
}

// WriteHeader sends an HTTP response header with the provided status code.
// Before sending, we take out the matching headers, which ServeNext adds to the request.
func (r *ResponseHeaderInterceptor) WriteHeader(code int) {
	if r.headersWritten {
		return
	}

	// Informational responses (such as 103 Early Hints) come before the final
	// one, so they must not mark the headers as written. 101 is final.
	if code >= http.StatusOK || code == http.StatusSwitchingProtocols {
		r.headersWritten = true
		r.statusCode = code
	}

	// If we have a regex pattern, intercept matching headers
	if r.headerRegex != nil {
		responseHeaders := r.ResponseWriter.Header()

		// Check if debug mode is enabled (request has the debug header with matching value)
		debugMode := r.isDebugModeEnabled()

		// Iterate through all response headers
		// Delete matching headers immediately to avoid double iteration
		for headerName, values := range responseHeaders {
			// Check if header name matches the regex (case-insensitive via regex flag)
			if r.headerRegex.MatchString(headerName) {
				// Move header from response to request
				for _, value := range values {
					r.movedHeader.Add(headerName, value)
				}
				// Remove from response only if debug mode is NOT enabled
				if !debugMode {
					responseHeaders.Del(headerName)
					r.logger.Debug("moved header from response to request",
						"header", headerName,
						"values", values,
						"path", r.req.URL.Path)
				} else {
					r.logger.Debug("moved header from response to request (debug mode - keeping in response)",
						"header", headerName,
						"values", values,
						"path", r.req.URL.Path)
				}
			}
		}
	}

	r.ResponseWriter.WriteHeader(code)
}

// Write writes the data to the connection as part of an HTTP reply.
func (r *ResponseHeaderInterceptor) Write(b []byte) (int, error) {
	if !r.headersWritten {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(b)
	if err == nil && r.isStreaming() {
		r.Flush()
	}
	return n, err
}

// isStreaming reports whether the response has to reach the client as it is written.
// Traefik runs plugins in Yaegi, which hides Flush from the reverse proxy, so Write
// flushes in the same cases as httputil.ReverseProxy: event streams and unknown length.
func (r *ResponseHeaderInterceptor) isStreaming() bool {
	header := r.ResponseWriter.Header()
	return header.Get("Content-Length") == "" || strings.HasPrefix(header.Get("Content-Type"), "text/event-stream")
}

// Flush sends buffered data to the client, so streamed responses are not held back.
// Headers are processed first because flushing sends them.
func (r *ResponseHeaderInterceptor) Flush() {
	flusher, ok := r.ResponseWriter.(http.Flusher)
	if !ok {
		return
	}
	if !r.headersWritten {
		r.WriteHeader(http.StatusOK)
	}
	flusher.Flush()
}

// Hijack hands the connection over to the caller, which protocol upgrades such as WebSocket need.
func (r *ResponseHeaderInterceptor) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("the underlying ResponseWriter does not support hijacking")
	}
	return hijacker.Hijack()
}

// isDebugModeEnabled checks if debug mode is enabled by verifying if the request
// contains the configured debug header with the configured value.
func (r *ResponseHeaderInterceptor) isDebugModeEnabled() bool {
	if r.debugRequestHeader == "" || r.debugRequestHeaderValue == "" {
		return false
	}

	// HTTP headers are case-insensitive, but Get() does case-insensitive lookup
	actualValue := r.nextHeader.Get(r.debugRequestHeader)
	return actualValue == r.debugRequestHeaderValue
}
