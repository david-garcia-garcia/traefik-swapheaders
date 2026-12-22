package interceptor

import (
	"net/http"
	"regexp"

	"log/slog"
)

// ResponseHeaderInterceptor wraps http.ResponseWriter to intercept response headers
// and move matching headers from response to request (for logging purposes)
type ResponseHeaderInterceptor struct {
	http.ResponseWriter
	req                     *http.Request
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
		headerRegex:             headerRegex,
		logger:                  logger,
		debugRequestHeader:      debugRequestHeader,
		debugRequestHeaderValue: debugRequestHeaderValue,
	}
}

// Header returns the header map that will be sent by WriteHeader.
func (r *ResponseHeaderInterceptor) Header() http.Header {
	return r.ResponseWriter.Header()
}

// WriteHeader sends an HTTP response header with the provided status code.
// Before sending, we check all headers and move matching ones to the request.
func (r *ResponseHeaderInterceptor) WriteHeader(code int) {
	if r.headersWritten {
		return
	}
	r.headersWritten = true
	r.statusCode = code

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
					r.req.Header.Add(headerName, value)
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
	return r.ResponseWriter.Write(b)
}

// isDebugModeEnabled checks if debug mode is enabled by verifying if the request
// contains the configured debug header with the configured value.
func (r *ResponseHeaderInterceptor) isDebugModeEnabled() bool {
	if r.debugRequestHeader == "" || r.debugRequestHeaderValue == "" {
		return false
	}

	// HTTP headers are case-insensitive, but Get() does case-insensitive lookup
	actualValue := r.req.Header.Get(r.debugRequestHeader)
	return actualValue == r.debugRequestHeaderValue
}
