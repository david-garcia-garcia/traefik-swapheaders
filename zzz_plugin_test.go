package traefik_swapheaders

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/interceptor"
	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

const (
	pluginName         = "swapheaders"
	testMetricsValue   = "request-count:123"
	testKeptValue      = "should-stay"
	testMetricsHeader  = "X-App-Metrics"
	testHeaderRegex    = "^x-(app|metrics)-"
	testAppHeaderRegex = "^x-app-"
)

// newLoggingConfig returns the rules that log the matching response headers without sending them
// to the client, and that remove the values sent by the client.
func newLoggingConfig(headerRegex string) *Config {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: rules.ActionDelete, Target: rules.SetRequest, HeaderRegex: headerRegex}}
	cfg.OnResponse = []rules.Rule{{Action: rules.ActionMove, From: rules.SetResponse, To: rules.SetRequest, HeaderRegex: headerRegex}}
	return cfg
}

type testHandler struct {
	responseHeaders map[string]string
}

func (h *testHandler) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	for key, value := range h.responseHeaders {
		rw.Header().Set(key, value)
	}
	rw.WriteHeader(http.StatusOK)
	_, _ = rw.Write([]byte("OK"))
}

func TestNew(t *testing.T) {
	t.Run("NoNextHandler", func(t *testing.T) {
		plugin, err := New(context.TODO(), nil, newLoggingConfig("^x-test-"), pluginName)
		if err == nil {
			t.Errorf("expected error, but got none")
		}
		if plugin != nil {
			t.Error("expected plugin to be nil, but is not")
		}
	})

	t.Run("NoConfig", func(t *testing.T) {
		plugin, err := New(context.TODO(), &testHandler{}, nil, pluginName)
		if err == nil {
			t.Errorf("expected error, but got none")
		}
		if plugin != nil {
			t.Error("expected plugin to be nil, but is not")
		}
	})

	t.Run("InvalidRegex", func(t *testing.T) {
		plugin, err := New(context.TODO(), &testHandler{}, newLoggingConfig("[invalid(regex"), pluginName)
		if err == nil {
			t.Errorf("expected error for invalid regex, but got none")
		}
		if plugin != nil {
			t.Error("expected plugin to be nil, but is not")
		}
	})

	t.Run("ValidConfig", func(t *testing.T) {
		plugin, err := New(context.TODO(), &testHandler{}, newLoggingConfig("^x-test-"), pluginName)
		if err != nil {
			t.Errorf("expected no error, but got: %v", err)
		}
		if plugin == nil {
			t.Error("expected plugin not to be nil")
		}
	})

	t.Run("NoRules", func(t *testing.T) {
		plugin, err := New(context.TODO(), &testHandler{}, &Config{}, pluginName)
		if err != nil {
			t.Errorf("expected no error, but got: %v", err)
		}
		if plugin == nil {
			t.Error("expected plugin not to be nil")
		}
	})
}

func TestPlugin_ServeHTTP(t *testing.T) {
	t.Run("MovesMatchingHeadersToRequest", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testMetricsValue,
				"X-App-Info":      "version:1.0.0",
				"X-Other-Header":  testKeptValue,
			},
		}

		cfg := newLoggingConfig(testHeaderRegex)

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Check that matching headers were moved to request
		if req.Header.Get(testMetricsHeader) != testMetricsValue {
			t.Errorf("expected X-App-Metrics in request headers, got: %s", req.Header.Get(testMetricsHeader))
		}
		if req.Header.Get("X-App-Info") != "version:1.0.0" {
			t.Errorf("expected X-App-Info in request headers, got: %s", req.Header.Get("X-App-Info"))
		}

		// Check that matching headers were removed from response
		if rr.Header().Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics to be removed from response, got: %s", rr.Header().Get(testMetricsHeader))
		}
		if rr.Header().Get("X-App-Info") != "" {
			t.Errorf("expected X-App-Info to be removed from response, got: %s", rr.Header().Get("X-App-Info"))
		}

		// Check that non-matching headers remain in response
		if rr.Header().Get("X-Other-Header") != testKeptValue {
			t.Errorf("expected X-Other-Header to remain in response, got: %s", rr.Header().Get("X-Other-Header"))
		}
	})

	t.Run("DoesNotMoveNonMatchingHeaders", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				"X-Other-Header": testKeptValue,
			},
		}

		cfg := newLoggingConfig(testHeaderRegex)

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Check that non-matching headers are NOT in request
		if req.Header.Get("X-Other-Header") != "" {
			t.Errorf("expected X-Other-Header NOT in request headers, got: %s", req.Header.Get("X-Other-Header"))
		}

		// Check that non-matching headers remain in response
		if rr.Header().Get("X-Other-Header") != testKeptValue {
			t.Errorf("expected X-Other-Header to remain in response, got: %s", rr.Header().Get("X-Other-Header"))
		}
	})

	t.Run("CaseInsensitiveMatching", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				"x-app-metrics": "lowercase",
				"X-APP-INFO":    "uppercase",
			},
		}

		cfg := newLoggingConfig(testHeaderRegex)

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Both should be moved (case-insensitive matching)
		if req.Header.Get("x-app-metrics") == "" && req.Header.Get(testMetricsHeader) == "" {
			t.Error("expected x-app-metrics to be moved to request (case-insensitive)")
		}
		if req.Header.Get("X-APP-INFO") == "" && req.Header.Get("X-App-Info") == "" {
			t.Error("expected X-APP-INFO to be moved to request (case-insensitive)")
		}
	})

	t.Run("NoRules", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testKeptValue,
			},
		}

		cfg := CreateConfig()

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Headers should NOT be moved when there are no rules
		if req.Header.Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics NOT in request headers without rules, got: %s", req.Header.Get(testMetricsHeader))
		}

		// Headers should remain in response
		if rr.Header().Get(testMetricsHeader) != testKeptValue {
			t.Errorf("expected X-App-Metrics to remain in response, got: %s", rr.Header().Get(testMetricsHeader))
		}
	})

	t.Run("MultipleValues", func(t *testing.T) {
		handler := http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			rw.Header().Add(testMetricsHeader, "value1")
			rw.Header().Add(testMetricsHeader, "value2")
			rw.WriteHeader(http.StatusOK)
		})

		cfg := newLoggingConfig(testAppHeaderRegex)

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Both values should be in request
		values := req.Header.Values(testMetricsHeader)
		if len(values) != 2 {
			t.Errorf("expected 2 values in request, got: %d", len(values))
		}
		if !contains(values, "value1") || !contains(values, "value2") {
			t.Errorf("expected both values in request, got: %v", values)
		}

		// Header should be removed from response
		if rr.Header().Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics to be removed from response")
		}
	})
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// compileTestRules returns a list with one delete rule.
func compileTestRules(t *testing.T, phase rules.Phase) *rules.List {
	t.Helper()

	target := rules.SetRequest
	if phase == rules.OnResponse {
		target = rules.SetResponse
	}
	configured := []rules.Rule{{Action: rules.ActionDelete, Target: target, HeaderRegex: "^x-test-"}}
	list, err := rules.Compile(phase, configured, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestInterceptor_WriteHeader(t *testing.T) {
	t.Run("OnlyWritesHeaderOnce", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		headerInterceptor := interceptor.New(rr, req, compileTestRules(t, rules.OnRequest), compileTestRules(t, rules.OnResponse))

		// First call
		headerInterceptor.WriteHeader(http.StatusOK)
		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		// Second call should be ignored
		headerInterceptor.WriteHeader(http.StatusInternalServerError)
		if rr.Code != http.StatusOK {
			t.Errorf("expected status to remain %d, got %d", http.StatusOK, rr.Code)
		}
	})
}

func TestInterceptor_Write(t *testing.T) {
	t.Run("CallsWriteHeaderIfNotCalled", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		headerInterceptor := interceptor.New(rr, req, compileTestRules(t, rules.OnRequest), compileTestRules(t, rules.OnResponse))

		// Write without calling WriteHeader first
		if _, err := headerInterceptor.Write([]byte("test")); err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		// WriteHeader should have been called automatically
		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}
		if rr.Body.String() != "test" {
			t.Errorf("expected body 'test', got '%s'", rr.Body.String())
		}
	})
}
