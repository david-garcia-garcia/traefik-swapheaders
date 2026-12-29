// Package interceptor runs the header rules before the next handler and before its response is sent.
package interceptor

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// Interceptor runs the header rules around one call to the next handler. It wraps
// http.ResponseWriter to run the response rules before the headers are sent.
type Interceptor struct {
	http.ResponseWriter
	req        *http.Request
	onRequest  *rules.List
	onResponse *rules.List

	nextHeader     http.Header // copy of the request headers used by the next handler
	sets           rules.HeaderSets
	requestBefore  http.Header // copies of the headers before the response rules, for the trailers
	responseBefore http.Header
	headersWritten bool
	hijacked       bool
}

// New creates the interceptor of one request.
func New(rw http.ResponseWriter, req *http.Request, onRequest, onResponse *rules.List) *Interceptor {
	return &Interceptor{
		ResponseWriter: rw,
		req:            req,
		onRequest:      onRequest,
		onResponse:     onResponse,
		sets:           rules.HeaderSets{Path: req.URL.Path},
	}
}

// ServeNext applies the request rules, and calls the next handler with its own copy of the
// request headers. The original ones, which the access log reads, are updated only after the
// handler has returned. The map must not be shared: Traefik's mirroring service keeps reading
// it from another goroutine, and a concurrent write would stop the whole process with a fatal error.
func (r *Interceptor) ServeNext(next http.Handler) {
	if r.onRequest.Uses(rules.SetOriginalRequest) || r.onResponse.Uses(rules.SetOriginalRequest) {
		r.sets.Original = rules.NewHeaders(headersWithHost(r.req.Header, r.req.Host))
	}
	nextReq := r.applyRequestRules()

	// Deferred because the reverse proxy panics to abort a response, which is logged too
	defer r.updateRequestHeaders()

	if r.onResponse.Empty() {
		next.ServeHTTP(r.ResponseWriter, nextReq)
		return
	}

	// The next handler can change its headers at any time, so the response rules use a copy
	if r.onResponse.Uses(rules.SetRequest) {
		r.requestBefore = headersWithHost(r.nextHeader, nextReq.Host)
		r.sets.Request = rules.NewRecordedHeaders(r.requestBefore.Clone())
	}
	next.ServeHTTP(r, nextReq)

	if r.hijacked {
		return
	}
	// The server sends the headers itself when the handler writes nothing
	if !r.headersWritten {
		r.applyResponseRules(http.StatusOK)
	}
	// The server sends the trailers after this, and reads them from the same map as the headers
	if rules.HasTrailers(r.Header()) {
		r.applyTrailerRules()
	}
}

// applyResponseRules applies the rules to the final response.
func (r *Interceptor) applyResponseRules(code int) {
	r.headersWritten = true
	r.sets.Status = code
	r.sets.Response = rules.NewHeaders(r.Header())
	r.responseBefore = r.Header().Clone()
	r.onResponse.Apply(r.sets)
}

// applyTrailerRules applies the rules to the headers that the service sent after the body.
func (r *Interceptor) applyTrailerRules() {
	before := r.sets
	before.Response = rules.NewHeaders(r.responseBefore)
	if r.requestBefore != nil {
		before.Request = rules.NewHeaders(r.requestBefore)
	}
	r.onResponse.ApplyTrailers(before, r.Header())
}

// writeInformational sends a response that comes before the final one, such as 103 Early Hints.
func (r *Interceptor) writeInformational(code int) {
	header := r.Header()
	r.sets.Status = code
	before := r.onResponse.ApplyInformational(r.sets, header)
	r.ResponseWriter.WriteHeader(code)

	// The final response uses the same map, and its rules need the headers as they were
	for name, values := range before {
		header[name] = values
	}
}

// applyRequestRules returns the request for the next handler.
func (r *Interceptor) applyRequestRules() *http.Request {
	header := headersWithHost(r.req.Header, r.req.Host)
	r.onRequest.Apply(rules.HeaderSets{Original: r.sets.Original, Request: rules.NewHeaders(header), Path: r.sets.Path})

	nextReq := r.req.WithContext(r.req.Context())
	nextReq.Host = header.Get(rules.HostHeader)
	delete(header, rules.HostHeader)
	nextReq.Header = header
	r.nextHeader = header
	return nextReq
}

// updateRequestHeaders applies to the original request the changes made by the request rules
// and by the next handlers, and then the ones made by the response rules.
func (r *Interceptor) updateRequestHeaders() {
	header := r.req.Header
	for name := range header {
		if _, ok := r.nextHeader[name]; !ok {
			delete(header, name)
		}
	}
	for name, values := range r.nextHeader {
		// Copied so that the original request never shares a slice with the next handlers
		header[name] = append([]string(nil), values...)
	}
	if r.onResponse.Uses(rules.SetRequest) {
		r.sets.Request.ApplyChanges(header)
	}
}

// headersWithHost returns a copy of the headers that also has the host, for the rules.
func headersWithHost(header http.Header, host string) http.Header {
	withHost := header.Clone()
	if withHost == nil {
		withHost = make(http.Header)
	}
	delete(withHost, rules.HostHeader)
	if host != "" {
		withHost[rules.HostHeader] = []string{host}
	}
	return withHost
}

// WriteHeader applies the response rules and sends the headers with the provided status code.
func (r *Interceptor) WriteHeader(code int) {
	if r.headersWritten {
		return
	}

	// 101 is final, unlike the other informational responses
	if code < http.StatusOK && code != http.StatusSwitchingProtocols {
		r.writeInformational(code)
		return
	}

	r.applyResponseRules(code)
	r.ResponseWriter.WriteHeader(code)
}

// Write writes the data to the connection as part of an HTTP reply.
func (r *Interceptor) Write(b []byte) (int, error) {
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
func (r *Interceptor) isStreaming() bool {
	header := r.Header()
	return header.Get("Content-Length") == "" || strings.HasPrefix(header.Get("Content-Type"), "text/event-stream")
}

// Flush sends buffered data to the client, so streamed responses are not held back.
// Headers are processed first because flushing sends them.
func (r *Interceptor) Flush() {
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
func (r *Interceptor) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("the underlying ResponseWriter does not support hijacking")
	}
	conn, buffer, err := hijacker.Hijack()
	r.hijacked = err == nil
	return conn, buffer, err
}
