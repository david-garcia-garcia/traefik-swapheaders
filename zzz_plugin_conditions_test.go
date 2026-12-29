package traefik_swapheaders

import (
	"context"
	"net/http"
	"net/http/httptrace"
	"net/textproto"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

func markWhenStatus(name, pattern string) rules.Rule {
	return rules.Rule{Action: "set", Target: "response", Header: name, Value: "1", When: []rules.Condition{{From: "status", Pattern: pattern}}}
}

func TestPlugin_Conditions_StatusHoweverTheResponseEnds(t *testing.T) {
	tests := []struct {
		name    string
		respond http.HandlerFunc
		want    string
	}{
		{"WriteHeader", func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(http.StatusNotFound) }, "404"},
		{"Write", func(rw http.ResponseWriter, _ *http.Request) { _, _ = rw.Write([]byte("body")) }, "200"},
		{"Flush", func(rw http.ResponseWriter, _ *http.Request) { rw.(http.Flusher).Flush() }, "200"},
		{"Nothing", func(http.ResponseWriter, *http.Request) {}, "200"},
		{"Twice", func(rw http.ResponseWriter, _ *http.Request) {
			rw.WriteHeader(http.StatusBadGateway)
			rw.WriteHeader(http.StatusOK)
		}, "502"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := CreateConfig()
			cfg.OnResponse = []rules.Rule{markWhenStatus("Expected", "^"+tt.want+"$"), markWhenStatus("Other", "^(2..|404|502)$")}
			cfg.OnResponse[1].When[0].Not = true
			client := serveWithRules(t, cfg, newRulesRequest(nil), tt.respond).client
			assertHeader(t, "client", client, "Expected", "1")
			assertHeader(t, "client", client, "Other")
		})
	}
}

// originalRequest and request are only prepared when a rule uses them, also in a condition.
func TestPlugin_Conditions_ReadEveryHeaderSet(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnRequest = []rules.Rule{{Action: "set", Target: "request", Header: "X-A", Value: "rule"}}
	for _, condition := range []rules.Condition{
		{From: "originalRequest", Header: "X-A", Pattern: "^client$"},
		{From: "request", Header: "X-A", Pattern: "^rule$"},
		{From: "request", Header: "Host", Pattern: `^client\.example$`},
		{From: "response", Header: "X-A", Pattern: "^backend$"},
	} {
		cfg.OnResponse = []rules.Rule{{Action: "set", Target: "response", Header: "Marked", Value: "1", When: []rules.Condition{condition}}}
		result := serveWithRules(t, cfg, newRulesRequest(http.Header{"X-A": {"client"}}), respondWith(http.Header{"X-A": {"backend"}}))
		assertHeader(t, condition.From+" "+condition.Header, result.client, "Marked", "1")
		assertHeader(t, "logged", result.logged, "X-A", "rule")
	}
}

func TestPlugin_Conditions_EarlyHintsHaveTheirOwnStatus(t *testing.T) {
	cfg := CreateConfig()
	cfg.OnResponse = []rules.Rule{
		{Action: "delete", Target: "response", Header: "Link", When: []rules.Condition{{From: "status", Pattern: "^103$"}}},
		{Action: "delete", Target: "response", Header: "X-Final", When: []rules.Condition{{From: "status", Pattern: "^200$"}}},
	}
	server, _ := newRulesServer(t, cfg, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Link", "a")
		rw.Header().Set("X-Final", "1")
		rw.WriteHeader(http.StatusEarlyHints)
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

	assertHeader(t, "hint", hints, "Link")
	assertHeader(t, "hint", hints, "X-Final", "1")
	assertHeader(t, "client", resp.Header, "Link", "a")
	assertHeader(t, "client", resp.Header, "X-Final")
}
