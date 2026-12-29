package traefik_swapheaders

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// A service can send a header after the body, and the rules that hide it have to hide it there too.
func TestPlugin_Trailers(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "delete", Target: "request", HeaderRegex: "^x-(moved|kept)$"}}
	cfg.OnResponse = []rules.Rule{
		{Action: "delete", Target: "response", Header: "X-Secret"},
		{Action: "move", From: "response", To: "request", Header: "X-Moved"},
		{Action: "replace", Target: "response", Header: "X-Token", Pattern: "secret", Replacement: "***"},
		{Action: "set", Target: "response", Header: "X-Added", Value: "1", Append: true},
		// The conditions see the response as it was before the rules, also for the trailers
		{Action: "delete", Target: "response", Header: "X-Conditional", When: []rules.Condition{{From: "response", Header: "X-Internal"}, {From: "status", Pattern: "^200$"}}},
		{Action: "delete", Target: "response", Header: "X-Internal"},
	}
	trailers := map[string]string{
		"X-Secret": "leaked", "X-Moved": "leaked", "X-Token": "a secret", "X-Conditional": "leaked", "X-Kept": "1",
	}

	announced := func(rw http.ResponseWriter, _ *http.Request) {
		for name := range trailers {
			rw.Header().Add("Trailer", name)
		}
		rw.Header().Set("X-Internal", "1")
		_, _ = io.WriteString(rw, "body")
		for name, value := range trailers {
			rw.Header().Set(name, value)
		}
	}
	unannounced := func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("X-Internal", "1")
		_, _ = io.WriteString(rw, "body")
		rw.(http.Flusher).Flush()
		for name, value := range trailers {
			rw.Header().Set(http.TrailerPrefix+name, value)
		}
	}
	proxied := func(service http.HandlerFunc) http.HandlerFunc {
		backend := httptest.NewServer(service)
		t.Cleanup(backend.Close)
		target, err := url.Parse(backend.URL)
		if err != nil {
			t.Fatal(err)
		}
		return httputil.NewSingleHostReverseProxy(target).ServeHTTP
	}

	services := map[string]http.HandlerFunc{
		"Announced": announced, "Unannounced": unannounced,
		"AnnouncedProxied": proxied(announced), "UnannouncedProxied": proxied(unannounced),
	}
	for name, service := range services {
		for _, http2 := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "HTTP1", true: "HTTP2"}[http2], func(t *testing.T) {
				plugin, err := New(context.Background(), service, cfg, pluginName)
				if err != nil {
					t.Fatal(err)
				}
				logged := make(chan http.Header, 1)
				server := httptest.NewUnstartedServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
					plugin.ServeHTTP(rw, req)
					logged <- req.Header
				}))
				server.EnableHTTP2 = http2
				server.StartTLS()
				defer server.Close()

				resp, err := server.Client().Get(server.URL)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = resp.Body.Close() }()
				if body, err := io.ReadAll(resp.Body); err != nil || string(body) != "body" {
					t.Fatalf("expected the whole body, got %q (error: %v)", body, err)
				}
				if (resp.ProtoMajor == 2) != http2 {
					t.Fatalf("unexpected protocol %s", resp.Proto)
				}

				assertHeader(t, "client", resp.Header, "X-Added", "1")
				assertHeader(t, "client", resp.Header, "X-Internal")
				for _, hidden := range []string{"X-Secret", "X-Moved", "X-Conditional", "X-Added"} {
					assertHeader(t, "trailer", resp.Trailer, hidden)
				}
				assertHeader(t, "trailer", resp.Trailer, "X-Token", "a ***")
				assertHeader(t, "trailer", resp.Trailer, "X-Kept", "1")
				assertHeader(t, "logged", <-logged, "X-Moved")
			})
		}
	}
}
