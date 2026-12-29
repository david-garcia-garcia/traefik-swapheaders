package traefik_swapheaders

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"testing"
	"time"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// newRulesServer serves next through the plugin. The logged headers of each request go to the channel.
func newRulesServer(t *testing.T, cfg *Config, next http.HandlerFunc) (*httptest.Server, <-chan http.Header) {
	t.Helper()

	plugin, err := New(context.Background(), next, cfg, pluginName)
	if err != nil {
		t.Fatal(err)
	}
	logged := make(chan http.Header, 1)
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		plugin.ServeHTTP(rw, req)
		logged <- req.Header
	}))
	t.Cleanup(server.Close)
	return server, logged
}

func TestPlugin_Rules_EarlyHints(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnResponse = []rules.Rule{
		{Action: "delete", Target: "response", Header: "Server"},
		{Action: "move", From: "response", To: "request", Header: "X-App-User"},
		{Action: "set", Target: "response", Header: "X-Added", Value: "1", Append: true},
	}

	// A value that is only sent with the hints must not be logged, and even less without the replace
	cfg.OnResponse = append(cfg.OnResponse,
		rules.Rule{Action: "replace", Target: "response", HeaderRegex: "^x-token", Pattern: "secret", Replacement: "***"},
		rules.Rule{Action: "move", From: "response", To: "request", HeaderRegex: "^x-token", Append: true},
	)

	endings := map[string]http.HandlerFunc{
		"FinalWriteHeader": func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(http.StatusOK) },
		"FinalImplicit":    func(http.ResponseWriter, *http.Request) {},
	}
	for name, end := range endings {
		t.Run(name, func(t *testing.T) {
			setHeaders := func(rw http.ResponseWriter, user string) {
				rw.Header().Set("Link", "</a.css>; rel=preload")
				rw.Header().Set("Server", "secret")
				rw.Header().Set("X-App-User", user)
			}
			server, logged := newRulesServer(t, cfg, func(rw http.ResponseWriter, r *http.Request) {
				setHeaders(rw, "hint")
				rw.Header().Set("X-Token", "secret")
				rw.Header().Set("X-Token-Hint", "secret")
				rw.WriteHeader(http.StatusEarlyHints)
				rw.Header().Del("X-Token-Hint")
				setHeaders(rw, "final")
				end(rw, r)
			})

			var hints http.Header
			trace := &httptrace.ClientTrace{Got1xxResponse: func(_ int, header textproto.MIMEHeader) error {
				hints = http.Header(header)
				return nil
			}}
			req, err := http.NewRequestWithContext(httptrace.WithClientTrace(context.Background(), trace), http.MethodGet, server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()

			assertHeader(t, "hint", hints, "Link", "</a.css>; rel=preload")
			assertHeader(t, "hint", hints, "Server")
			assertHeader(t, "hint", hints, "X-App-User")
			assertHeader(t, "hint", hints, "X-Added")
			assertHeader(t, "client", resp.Header, "Server")
			assertHeader(t, "client", resp.Header, "X-App-User")
			assertHeader(t, "client", resp.Header, "X-Added", "1")
			header := <-logged
			assertHeader(t, "logged", header, "X-App-User", "final")
			assertHeader(t, "logged", header, "X-Token", "***") // set before the hints, and kept for the final response
			assertHeader(t, "logged", header, "X-Token-Hint")
			assertHeader(t, "hint", hints, "X-Token")
		})
	}
}

func TestPlugin_Rules_UpgradesKeepWorking(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "set", Target: "request", Header: "X-Early", Value: "1"}}
	cfg.OnResponse = []rules.Rule{{Action: "set", Target: "request", Header: "X-Late", Value: "1"}}

	server, logged := newRulesServer(t, cfg, func(rw http.ResponseWriter, _ *http.Request) {
		conn, _, err := rw.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: test\r\nConnection: Upgrade\r\n\r\n")
	})

	conn, err := net.DialTimeout("tcp", server.Listener.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: test\r\nConnection: Upgrade\r\nUpgrade: test\r\n\r\n")

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("expected status %d, got %d", http.StatusSwitchingProtocols, resp.StatusCode)
	}

	header := <-logged
	assertHeader(t, "logged", header, "X-Early", "1")
	assertHeader(t, "logged", header, "X-Late")
}

func TestPlugin_Rules_StreamWithoutBuffering(t *testing.T) {
	flush := func(rw http.ResponseWriter) { rw.(http.Flusher).Flush() }
	requestRule := rules.Rule{Action: "set", Target: "request", Header: "X-Early", Value: "1"}

	tests := []struct {
		name  string
		cfg   *Config
		flush func(http.ResponseWriter)
	}{
		{"OnlyRequestRules", &Config{OnRequest: []rules.Rule{requestRule}}, flush},
		{"ResponseRules", &Config{OnResponse: []rules.Rule{requestRule}}, flush},
		// The reverse proxy cannot flush through Yaegi, so the plugin does it on each write
		{"ResponseRulesWithoutFlush", &Config{OnResponse: []rules.Rule{requestRule}}, func(http.ResponseWriter) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			release := make(chan struct{})
			server, _ := newRulesServer(t, tt.cfg, func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(rw, "data\n")
				tt.flush(rw)
				<-release
			})
			t.Cleanup(func() { close(release) })

			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if line, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil || line != "data\n" {
				t.Errorf("expected the data while the handler is still running, got %q (error: %v)", line, err)
			}
		})
	}
}
