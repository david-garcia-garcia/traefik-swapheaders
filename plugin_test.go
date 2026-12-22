package traefik_swapheaders

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/interceptor"
)

const (
	pluginName         = "swapheaders"
	testMetricsValue   = "request-count:123"
	testKeptValue      = "should-stay"
	testMetricsHeader  = "X-App-Metrics"
	testHeaderRegex    = "^x-(app|metrics)-"
	testAppHeaderRegex = "^x-app-"
	testDebugHeader    = "X-Debug-Mode"
	testDebugValue     = "true"
)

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
		plugin, err := New(context.TODO(), nil, &Config{ResponseHeaderToRequestRegex: "^x-test-"}, pluginName)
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
		plugin, err := New(context.TODO(), &testHandler{}, &Config{ResponseHeaderToRequestRegex: "[invalid(regex"}, pluginName)
		if err == nil {
			t.Errorf("expected error for invalid regex, but got none")
		}
		if plugin != nil {
			t.Error("expected plugin to be nil, but is not")
		}
	})

	t.Run("ValidConfig", func(t *testing.T) {
		plugin, err := New(context.TODO(), &testHandler{}, &Config{ResponseHeaderToRequestRegex: "^x-test-"}, pluginName)
		if err != nil {
			t.Errorf("expected no error, but got: %v", err)
		}
		if plugin == nil {
			t.Error("expected plugin not to be nil")
		}
	})

	t.Run("NoRegex", func(t *testing.T) {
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

		cfg := &Config{
			ResponseHeaderToRequestRegex: testHeaderRegex,
		}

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

		cfg := &Config{
			ResponseHeaderToRequestRegex: testHeaderRegex,
		}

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

		cfg := &Config{
			ResponseHeaderToRequestRegex: testHeaderRegex,
		}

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

	t.Run("NoRegexConfigured", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testKeptValue,
			},
		}

		cfg := &Config{
			ResponseHeaderToRequestRegex: "",
		}

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Headers should NOT be moved when no regex is configured
		if req.Header.Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics NOT in request headers when no regex, got: %s", req.Header.Get(testMetricsHeader))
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

		cfg := &Config{
			ResponseHeaderToRequestRegex: testAppHeaderRegex,
		}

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

func TestResponseHeaderInterceptor_WriteHeader(t *testing.T) {
	t.Run("OnlyWritesHeaderOnce", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		regex := regexp.MustCompile("^x-test-")

		headerInterceptor := interceptor.NewResponseHeaderInterceptor(rr, req, regex, nil, "", "")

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

func TestResponseHeaderInterceptor_Write(t *testing.T) {
	t.Run("CallsWriteHeaderIfNotCalled", func(t *testing.T) {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		regex := regexp.MustCompile("^x-test-")

		headerInterceptor := interceptor.NewResponseHeaderInterceptor(rr, req, regex, nil, "", "")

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

func TestPlugin_ServeHTTP_DebugMode(t *testing.T) {
	t.Run("KeepsHeadersInResponseWhenDebugHeaderMatches", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testMetricsValue,
			},
		}

		cfg := &Config{
			ResponseHeaderToRequestRegex: testAppHeaderRegex,
			DebugRequestHeader:           testDebugHeader,
			DebugRequestHeaderValue:      testDebugValue,
		}

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(testDebugHeader, testDebugValue)
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Header should be moved to request
		if req.Header.Get(testMetricsHeader) != testMetricsValue {
			t.Errorf("expected X-App-Metrics in request headers, got: %s", req.Header.Get(testMetricsHeader))
		}

		// Header should still be in response (debug mode)
		if rr.Header().Get(testMetricsHeader) != testMetricsValue {
			t.Errorf("expected X-App-Metrics to remain in response (debug mode), got: %s", rr.Header().Get(testMetricsHeader))
		}
	})

	t.Run("RemovesHeadersWhenDebugHeaderDoesNotMatch", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testMetricsValue,
			},
		}

		cfg := &Config{
			ResponseHeaderToRequestRegex: testAppHeaderRegex,
			DebugRequestHeader:           testDebugHeader,
			DebugRequestHeaderValue:      testDebugValue,
		}

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(testDebugHeader, "false") // Wrong value
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Header should be moved to request
		if req.Header.Get(testMetricsHeader) != testMetricsValue {
			t.Errorf("expected X-App-Metrics in request headers, got: %s", req.Header.Get(testMetricsHeader))
		}

		// Header should be removed from response (debug mode not enabled)
		if rr.Header().Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics to be removed from response, got: %s", rr.Header().Get(testMetricsHeader))
		}
	})

	t.Run("RemovesHeadersWhenDebugHeaderNotPresent", func(t *testing.T) {
		handler := &testHandler{
			responseHeaders: map[string]string{
				testMetricsHeader: testMetricsValue,
			},
		}

		cfg := &Config{
			ResponseHeaderToRequestRegex: testAppHeaderRegex,
			DebugRequestHeader:           testDebugHeader,
			DebugRequestHeaderValue:      testDebugValue,
		}

		plugin, err := New(context.TODO(), handler, cfg, pluginName)
		if err != nil {
			t.Fatalf("expected no error, but got: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		// No debug header set
		rr := httptest.NewRecorder()

		plugin.ServeHTTP(rr, req)

		// Header should be moved to request
		if req.Header.Get(testMetricsHeader) != testMetricsValue {
			t.Errorf("expected X-App-Metrics in request headers, got: %s", req.Header.Get(testMetricsHeader))
		}

		// Header should be removed from response (debug mode not enabled)
		if rr.Header().Get(testMetricsHeader) != "" {
			t.Errorf("expected X-App-Metrics to be removed from response, got: %s", rr.Header().Get(testMetricsHeader))
		}
	})
}
