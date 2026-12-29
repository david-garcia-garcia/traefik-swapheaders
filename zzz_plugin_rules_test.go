package traefik_swapheaders

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// rulesResult is what each party sees after one request.
type rulesResult struct {
	backend     http.Header
	backendHost string
	logged      http.Header
	client      http.Header
}

// serveWithRules sends the request through the plugin to a handler that runs respond.
func serveWithRules(t *testing.T, cfg *Config, req *http.Request, respond http.HandlerFunc) rulesResult {
	t.Helper()

	var result rulesResult
	plugin, err := New(context.Background(), http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		result.backend, result.backendHost = r.Header.Clone(), r.Host
		respond(rw, r)
	}), cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	plugin.ServeHTTP(recorder, req)
	result.logged, result.client = req.Header, recorder.Result().Header
	return result
}

func newRulesRequest(headers http.Header) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "http://client.example/test", nil)
	for name, values := range headers {
		req.Header[name] = values
	}
	return req
}

func respondWith(headers http.Header) http.HandlerFunc {
	return func(rw http.ResponseWriter, _ *http.Request) {
		for name, values := range headers {
			rw.Header()[name] = append([]string(nil), values...)
		}
		rw.WriteHeader(http.StatusOK)
	}
}

func assertHeader(t *testing.T, where string, headers http.Header, name string, want ...string) {
	t.Helper()
	if got := headers.Values(name); !reflect.DeepEqual(got, want) {
		t.Errorf("expected %s %s to be %v, got %v", where, name, want, got)
	}
}

func TestPlugin_Rules_WhoSeesEachWrite(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "set", Target: "request", Header: "X-Early", Value: "1"}}
	cfg.OnResponse = []rules.Rule{
		{Action: "set", Target: "request", Header: "X-Late", Value: "1"},
		{Action: "set", Target: "response", Header: "X-Client", Value: "1"},
	}
	result := serveWithRules(t, cfg, newRulesRequest(nil), respondWith(nil))

	assertHeader(t, "backend", result.backend, "X-Early", "1")
	assertHeader(t, "logged", result.logged, "X-Early", "1")
	assertHeader(t, "client", result.client, "X-Early")

	assertHeader(t, "backend", result.backend, "X-Late")
	assertHeader(t, "logged", result.logged, "X-Late", "1")
	assertHeader(t, "client", result.client, "X-Late")

	assertHeader(t, "backend", result.backend, "X-Client")
	assertHeader(t, "logged", result.logged, "X-Client")
	assertHeader(t, "client", result.client, "X-Client", "1")
}

// The case described in https://github.com/tomMoulard/htransformation/pull/127#discussion_r5066903324
func TestPlugin_Rules_OriginalRequestSurvives(t *testing.T) {
	const header = "X-Request-Id"
	copyFrom := func(set, toHeader string) rules.Rule {
		return rules.Rule{Action: "copy", From: set, To: "response", Header: header, ToHeader: toHeader}
	}

	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "delete", Target: "request", Header: header}}
	cfg.OnResponse = []rules.Rule{copyFrom("originalRequest", ""), copyFrom("request", "X-From-Request")}

	result := serveWithRules(t, cfg, newRulesRequest(http.Header{header: {"client-id"}}), func(rw http.ResponseWriter, r *http.Request) {
		// A later middleware that changes the headers in place
		r.Header.Set(header, "inner")
		rw.WriteHeader(http.StatusOK)
	})
	assertHeader(t, "backend", result.backend, header)
	assertHeader(t, "client", result.client, header, "client-id")
	assertHeader(t, "client", result.client, "X-From-Request")
}

func TestPlugin_Rules_LaterMiddlewares(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnResponse = []rules.Rule{
		{Action: "copy", From: "request", To: "response", Header: "X-Read"},
		{Action: "set", Target: "request", Header: "X-Overwritten", Value: "rule"},
		{Action: "set", Target: "request", Header: "X-Appended", Value: "rule", Append: true},
		{Action: "delete", Target: "request", Header: "X-Read"},
	}
	result := serveWithRules(t, cfg, newRulesRequest(http.Header{"X-Read": {"sent"}}), func(rw http.ResponseWriter, r *http.Request) {
		for _, name := range []string{"X-Read", "X-Overwritten", "X-Appended", "X-Untouched"} {
			r.Header.Set(name, "inner")
		}
		rw.WriteHeader(http.StatusOK)
	})

	assertHeader(t, "client", result.client, "X-Read", "sent")
	assertHeader(t, "logged", result.logged, "X-Read")
	assertHeader(t, "logged", result.logged, "X-Overwritten", "rule")
	assertHeader(t, "logged", result.logged, "X-Appended", "inner", "rule")
	assertHeader(t, "logged", result.logged, "X-Untouched", "inner")
}

func TestPlugin_Rules_Host(t *testing.T) {
	tests := []struct {
		name string
		rule rules.Rule
		want string
	}{
		{"Set", rules.Rule{Action: "set", Target: "request", Header: "host", Value: "new.example"}, "new.example"},
		{"Delete", rules.Rule{Action: "delete", Target: "request", Header: "Host"}, ""},
		{"Replace", rules.Rule{Action: "replace", Target: "request", Header: "Host", Pattern: "^client", Replacement: "backend"}, "backend.example"},
		{"Case", rules.Rule{Action: "case", Target: "request", Header: "Host", Value: "upper"}, "CLIENT.EXAMPLE"},
		{"CopyFromHeader", rules.Rule{Action: "copy", From: "request", To: "request", Header: "X-Tenant", ToHeader: "Host"}, "acme.example"},
		{"Join", rules.Rule{Action: "set", Target: "request", Header: "Host", Value: "8080", Append: true, Separator: ":"}, "client.example:8080"},
		{"RegexLeavesItAlone", rules.Rule{Action: "delete", Target: "request", HeaderRegex: ".*"}, "client.example"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := CreateConfig()
			cfg.OnRequest = []rules.Rule{tt.rule}
			cfg.OnResponse = []rules.Rule{{Action: "copy", From: "originalRequest", To: "response", Header: "Host", ToHeader: "X-Host"}}
			req := newRulesRequest(http.Header{"X-Tenant": {"acme.example"}})
			result := serveWithRules(t, cfg, req, respondWith(nil))

			if result.backendHost != tt.want {
				t.Errorf("expected the backend host %q, got %q", tt.want, result.backendHost)
			}
			if req.Host != "client.example" {
				t.Errorf("expected the original host to stay, got %q", req.Host)
			}
			assertHeader(t, "client", result.client, "X-Host", "client.example")
			assertHeader(t, "backend", result.backend, "Host")
			assertHeader(t, "logged", result.logged, "Host")
		})
	}
}

func TestPlugin_Rules_ApplyHoweverTheResponseEnds(t *testing.T) {
	tests := []struct {
		name string
		next http.HandlerFunc
	}{
		{"WriteHeader", func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(http.StatusNoContent) }},
		{"Write", func(rw http.ResponseWriter, _ *http.Request) { _, _ = rw.Write([]byte("body")) }},
		{"Flush", func(rw http.ResponseWriter, _ *http.Request) { rw.(http.Flusher).Flush() }},
		{"Nothing", func(http.ResponseWriter, *http.Request) {}},
		{"SwitchingProtocols", func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(http.StatusSwitchingProtocols) }},
		{"Twice", func(rw http.ResponseWriter, _ *http.Request) {
			rw.WriteHeader(http.StatusOK)
			rw.WriteHeader(http.StatusBadGateway)
			_, _ = rw.Write([]byte("body"))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := CreateConfig()
			cfg.OnResponse = []rules.Rule{
				{Action: "delete", Target: "response", Header: "Server"},
				{Action: "set", Target: "response", Header: "X-Count", Value: "1", Append: true},
				{Action: "set", Target: "request", Header: "X-Count", Value: "1", Append: true},
			}
			result := serveWithRules(t, cfg, newRulesRequest(nil), func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Server", "secret")
				tt.next(rw, r)
			})
			assertHeader(t, "client", result.client, "Server")
			assertHeader(t, "client", result.client, "X-Count", "1")
			assertHeader(t, "logged", result.logged, "X-Count", "1")
		})
	}
}

func TestPlugin_Rules_LogWhatARequestChangedWhenTheHandlerPanics(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "set", Target: "request", Header: "X-Early", Value: "1"}}
	cfg.OnResponse = []rules.Rule{{Action: "set", Target: "request", Header: "X-Late", Value: "1"}}
	plugin, err := New(context.Background(), http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}), cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	req := newRulesRequest(nil)
	func() {
		defer func() {
			if recover() == nil {
				t.Error("expected the panic to reach the server")
			}
		}()
		plugin.ServeHTTP(httptest.NewRecorder(), req)
	}()
	assertHeader(t, "logged", req.Header, "X-Early", "1")
	assertHeader(t, "logged", req.Header, "X-Late")
}

func TestPlugin_Rules_InvalidRuleStopsThePlugin(t *testing.T) {
	invalid := []rules.Rule{{Action: "set", Target: "request", Header: "A"}}
	for phase, cfg := range map[string]*Config{"onRequest": {OnRequest: invalid}, "onResponse": {OnResponse: invalid}} {
		_, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName)
		if want := pluginName + ": " + phase + "[0]: set needs value"; err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("expected %q, got %v", want, err)
		}
	}
}

func TestPlugin_Rules_WarnsAboutForgeableValues(t *testing.T) {
	forgeable := newLoggingConfig(testAppHeaderRegex)
	forgeable.OnRequest = nil

	for name, cfg := range map[string]*Config{"WithDelete": newLoggingConfig(testAppHeaderRegex), "WithoutDelete": forgeable} {
		t.Run(name, func(t *testing.T) {
			output := captureStdout(t, func() {
				if _, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName); err != nil {
					t.Error(err)
				}
			})
			warned := strings.Contains(output, "forge") && strings.Contains(output, "onResponse[0]")
			if want := name == "WithoutDelete"; warned != want {
				t.Errorf("expected a warning: %v, got %q", want, output)
			}
		})
	}
}

// captureStdout returns what run writes to the standard output, where the plugin logs.
func captureStdout(t *testing.T, run func()) string {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()
	run()
	_ = writer.Close()

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}

func TestPlugin_Rules_UnknownOptionStopsThePlugin(t *testing.T) {
	cfg := CreateConfig()
	cfg.Unknown = map[string]interface{}{"responseHeaderToRequestRegex": "^x-app-", "debug": true}
	_, err := New(context.Background(), http.NotFoundHandler(), cfg, pluginName)
	if want := pluginName + ": unknown options: debug, responseHeaderToRequestRegex"; err == nil || err.Error() != want {
		t.Errorf("expected %q, got %v", want, err)
	}
}

func TestPlugin_Rules_ConcurrentRequestsDoNotMix(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{
		{Action: "move", From: "request", To: "request", Header: "X-Id", ToHeader: "X-Moved"},
		{Action: "copy", From: "request", To: "request", Header: "X-Moved", ToHeader: "Host"},
	}
	cfg.OnResponse = []rules.Rule{
		{Action: "copy", From: "originalRequest", To: "response", Header: "X-Id"},
		{Action: "move", From: "response", To: "request", Header: "X-Backend", ToHeader: "X-Logged"},
	}
	plugin, err := New(context.Background(), http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Backend", r.Header.Get("X-Moved")+r.Host)
		rw.WriteHeader(http.StatusOK)
	}), cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	var group sync.WaitGroup
	for i := 0; i < 200; i++ {
		group.Add(1)
		go func(id string) {
			defer group.Done()
			req := newRulesRequest(http.Header{"X-Id": {id}})
			recorder := httptest.NewRecorder()
			plugin.ServeHTTP(recorder, req)
			assertHeader(t, "client", recorder.Header(), "X-Id", id)
			assertHeader(t, "logged", req.Header, "X-Logged", id+id)
		}(fmt.Sprintf("id-%d", i))
	}
	group.Wait()
}

func TestPlugin_Rules_ConcurrentHeaderWritesByLaterHandlers(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnResponse = []rules.Rule{
		{Action: "copy", From: "request", To: "response", HeaderRegex: "^x-"},
		{Action: "set", Target: "request", Header: "X-Late", Value: "1"},
	}
	for i := 0; i < 100; i++ {
		serveWithRules(t, cfg, newRulesRequest(http.Header{"X-A": {"1"}}), func(rw http.ResponseWriter, r *http.Request) {
			started, done := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(done)
				close(started)
				for j := 0; j < 200; j++ {
					r.Header.Set("X-Inner", "1")
				}
			}()
			<-started
			rw.WriteHeader(http.StatusOK)
			<-done
		})
	}
}
