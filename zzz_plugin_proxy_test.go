package traefik_swapheaders

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
	"time"
)

// newTestProxy serves backend through the plugin and a real reverse proxy.
func newTestProxy(t *testing.T, backend http.HandlerFunc) *httptest.Server {
	t.Helper()

	upstream := httptest.NewServer(backend)
	t.Cleanup(upstream.Close)

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}

	plugin, err := New(context.Background(), httputil.NewSingleHostReverseProxy(target), &Config{ResponseHeaderToRequestRegex: testHeaderRegex}, pluginName)
	if err != nil {
		t.Fatal(err)
	}

	front := httptest.NewServer(plugin)
	t.Cleanup(front.Close)

	return front
}

func TestPlugin_Proxy_EarlyHintsKeepFinalResponse(t *testing.T) {
	front := newTestProxy(t, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Link", "</a.css>; rel=preload")
		rw.WriteHeader(http.StatusEarlyHints)
		rw.Header().Set(testMetricsHeader, testMetricsValue)
		rw.WriteHeader(http.StatusNotFound)
	})

	resp, err := http.Get(front.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
	if got := resp.Header.Get(testMetricsHeader); got != "" {
		t.Errorf("expected %s not to reach the client, got: %s", testMetricsHeader, got)
	}
}

func TestPlugin_Proxy_StreamsWithoutBuffering(t *testing.T) {
	const event = "data: 1\n"
	release := make(chan struct{})

	front := newTestProxy(t, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "text/event-stream")
		rw.Header().Set(testMetricsHeader, testMetricsValue)
		_, _ = io.WriteString(rw, event)
		rw.(http.Flusher).Flush()
		<-release
	})
	// Runs before the servers close, so the backend never blocks the cleanup.
	t.Cleanup(func() { close(release) })

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(front.URL)
	if err != nil {
		t.Fatalf("expected the first event while the backend is still sending: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || line != event {
		t.Errorf("expected %q, got %q (error: %v)", event, line, err)
	}
	if got := resp.Header.Get(testMetricsHeader); got != "" {
		t.Errorf("expected %s not to reach the client, got: %s", testMetricsHeader, got)
	}
}

func TestPlugin_Proxy_AllowsProtocolUpgrade(t *testing.T) {
	front := newTestProxy(t, func(rw http.ResponseWriter, _ *http.Request) {
		conn, _, err := rw.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\nhello")
	})

	conn, err := net.Dial("tcp", front.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	_, _ = fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: test\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")

	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("expected status %d, got %d", http.StatusSwitchingProtocols, resp.StatusCode)
	}

	payload := make([]byte, len("hello"))
	if _, err := io.ReadFull(reader, payload); err != nil || string(payload) != "hello" {
		t.Errorf("expected the upgraded connection to deliver data, got %q (error: %v)", payload, err)
	}
}
