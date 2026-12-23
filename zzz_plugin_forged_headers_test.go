package traefik_swapheaders

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPlugin_ForgedRequestHeaders(t *testing.T) {
	const forged = "forged"

	tests := []struct {
		name            string
		keep            bool // turns removeMatchingRequestHeaders off
		responseHeaders map[string]string
		wantReceived    []string
		wantLogged      []string
	}{
		{
			name:            "OnlyResponseValueIsLogged",
			responseHeaders: map[string]string{testMetricsHeader: testMetricsValue},
			wantLogged:      []string{testMetricsValue},
		},
		{
			name: "RemovedWithoutMatchingResponseHeader",
		},
		{
			name:            "KeptWhenDisabled",
			keep:            true,
			responseHeaders: map[string]string{testMetricsHeader: testMetricsValue},
			wantReceived:    []string{forged},
			wantLogged:      []string{forged, testMetricsValue},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var received http.Header
			next := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
				received = req.Header.Clone()
				(&testHandler{responseHeaders: tt.responseHeaders}).ServeHTTP(rw, req)
			})

			cfg := CreateConfig()
			cfg.ResponseHeaderToRequestRegex = testHeaderRegex
			if tt.keep {
				cfg.RemoveMatchingRequestHeaders = false
			}
			plugin, err := New(context.Background(), next, cfg, pluginName)
			if err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set(testMetricsHeader, forged)
			req.Header.Set("X-Other-Header", testKeptValue)
			plugin.ServeHTTP(httptest.NewRecorder(), req)

			if got := received.Values(testMetricsHeader); !reflect.DeepEqual(got, tt.wantReceived) {
				t.Errorf("expected the app to receive %v, got %v", tt.wantReceived, got)
			}
			if got := received.Get("X-Other-Header"); got != testKeptValue {
				t.Errorf("expected non-matching headers to reach the app, got %q", got)
			}
			if got := req.Header.Values(testMetricsHeader); !reflect.DeepEqual(got, tt.wantLogged) {
				t.Errorf("expected request headers to end with %v, got %v", tt.wantLogged, got)
			}
		})
	}
}

func TestPlugin_ForgedRequestHeaders_DebugHeaderMatchingRegex(t *testing.T) {
	cfg := CreateConfig()
	cfg.ResponseHeaderToRequestRegex = testAppHeaderRegex
	cfg.DebugRequestHeader = "X-App-Debug"
	cfg.DebugRequestHeaderValue = testDebugValue

	handler := &testHandler{responseHeaders: map[string]string{testMetricsHeader: testMetricsValue}}
	plugin, err := New(context.Background(), handler, cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(cfg.DebugRequestHeader, testDebugValue)
	rr := httptest.NewRecorder()
	plugin.ServeHTTP(rr, req)

	if got := rr.Header().Get(testMetricsHeader); got != testMetricsValue {
		t.Errorf("expected debug mode to keep the header in the response, got %q", got)
	}
	if got := req.Header.Get(cfg.DebugRequestHeader); got != "" {
		t.Errorf("expected the debug header to be removed from the request, got %q", got)
	}
}
