package traefik_swapheaders

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

const testInnerHeader = "X-Inner"

// serveIsolated runs the plugin and returns the original request, whose headers are logged.
func serveIsolated(t *testing.T, next http.HandlerFunc) *http.Request {
	t.Helper()

	cfg := CreateConfig()
	cfg.ResponseHeaderToRequestRegex = testAppHeaderRegex
	plugin, err := New(context.Background(), next, cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Removed", testKeptValue)
	func() {
		defer func() { _ = recover() }()
		plugin.ServeHTTP(httptest.NewRecorder(), req)
	}()
	return req
}

func TestPlugin_LoggedRequestHeaders(t *testing.T) {
	tests := []struct {
		name string
		next http.HandlerFunc
		want []string
	}{
		{
			name: "FinalResponse",
			next: func(rw http.ResponseWriter, _ *http.Request) {
				rw.Header().Set(testMetricsHeader, testMetricsValue)
				rw.WriteHeader(http.StatusOK)
			},
			want: []string{testMetricsValue},
		},
		{
			name: "EarlyHintsBeforeFinalResponse",
			next: func(rw http.ResponseWriter, _ *http.Request) {
				rw.Header().Set(testMetricsHeader, "hint")
				rw.WriteHeader(http.StatusEarlyHints)
				rw.Header().Set(testMetricsHeader, "final")
				rw.WriteHeader(http.StatusOK)
			},
			want: []string{"hint", "final"},
		},
		{
			name: "AbortedResponse",
			next: func(rw http.ResponseWriter, _ *http.Request) {
				rw.Header().Set(testMetricsHeader, testMetricsValue)
				rw.WriteHeader(http.StatusOK)
				panic(http.ErrAbortHandler)
			},
			want: []string{testMetricsValue},
		},
		{
			name: "NoResponseWritten", // such as a hijacked connection
			next: func(http.ResponseWriter, *http.Request) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nextHeader http.Header
			req := serveIsolated(t, func(rw http.ResponseWriter, r *http.Request) {
				nextHeader = r.Header
				r.Header.Set(testInnerHeader, testKeptValue)
				r.Header.Del("X-Removed")
				tt.next(rw, r)
			})

			if got := req.Header.Values(testMetricsHeader); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("expected %v in the original request, got %v", tt.want, got)
			}
			if got := nextHeader.Values(testMetricsHeader); got != nil {
				t.Errorf("expected the next handler's headers to be left alone, got %v", got)
			}
			if got := req.Header.Get(testInnerHeader); got != testKeptValue {
				t.Errorf("expected headers added by the next handlers to be kept, got %q", got)
			}
			if got := req.Header.Get("X-Removed"); got != "" {
				t.Errorf("expected headers removed by the next handlers to be removed, got %q", got)
			}
		})
	}
}

// Reproduces what a mirroring service does behind a middleware that holds the response back:
// the headers are read in another goroutine while the response is sent. With a shared map
// this ends in "fatal error: concurrent map iteration and map write".
func TestPlugin_ConcurrentHeaderReads(t *testing.T) {
	for i := 0; i < 200; i++ {
		done := make(chan struct{})
		serveIsolated(t, func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set(testMetricsHeader, testMetricsValue)
			started := make(chan struct{})
			go func() {
				defer close(done)
				close(started)
				for j := 0; j < 200; j++ {
					_ = r.Header.Clone()
				}
			}()
			<-started
			rw.WriteHeader(http.StatusOK)
		})
		<-done
	}
}
