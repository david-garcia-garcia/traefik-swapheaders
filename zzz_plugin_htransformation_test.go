package traefik_swapheaders

import (
	"net/http"
	"testing"

	"github.com/david-garcia-garcia/traefik-swapheaders/pkg/rules"
)

// Bugs that https://github.com/tomMoulard/htransformation had, with the number of its issue or
// pull request. Several only affected the response, so every case runs on both sides.
func TestPlugin_HtransformationBugs(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		rules   []rules.Rule // without header sets, which depend on the side
		want    http.Header  // nil values mean that the header does not exist
	}{
		{
			name:    "33_NoMatchWithGroups",
			headers: http.Header{"X-A": {"other"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: "(z)(y)", Replacement: "$2"}},
			want:    http.Header{"X-A": {"other"}},
		},
		{
			name:    "33_MissingHeader",
			headers: http.Header{"X-A": {"kept"}},
			rules: []rules.Rule{
				{Action: "replace", Header: "X-Missing", Pattern: "(z)", Replacement: "$1"},
				{Action: "case", Header: "X-Missing", Value: "lower"},
				{Action: "copy", Header: "X-Missing", ToHeader: "X-Copied"},
				{Action: "move", Header: "X-Missing", ToHeader: "X-A"},
				{Action: "delete", Header: "X-Missing"},
			},
			want: http.Header{"X-A": {"kept"}, "X-Missing": nil, "X-Copied": nil},
		},
		{
			name:    "48_RepeatedHeaderKeepsEveryValue",
			headers: http.Header{"X-A": {"v1", "other", "v2"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: `^v(\d)$`, Replacement: "version-$1"}},
			want:    http.Header{"X-A": {"version-1", "other", "version-2"}},
		},
		{
			name:    "72_EveryMatchInOneValue",
			headers: http.Header{"X-A": {"input,input;input"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: "input", Replacement: "output"}},
			want:    http.Header{"X-A": {"output,output;output"}},
		},
		{
			name:    "97_SpacesAreKept",
			headers: http.Header{"X-A": {"1; a;2 ;  a3"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: "a", Replacement: " b "}},
			want:    http.Header{"X-A": {"1;  b ;2 ;   b 3"}},
		},
		{
			name:    "118_EmptyReplacementRemovesTheMatch",
			headers: http.Header{"X-A": {"a=1; Secure; Path=/", "b=2; Secure", "c=3"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: "; ?Secure"}},
			want:    http.Header{"X-A": {"a=1; Path=/", "b=2", "c=3"}},
		},
		{
			name:    "42_Set",
			headers: http.Header{"X-A": {"sent"}},
			rules:   []rules.Rule{{Action: "set", Header: "X-A", Value: "rule"}},
			want:    http.Header{"X-A": {"rule"}},
		},
		{
			name:    "58_Delete",
			headers: http.Header{"X-A": {"sent"}},
			rules:   []rules.Rule{{Action: "delete", Header: "X-A"}},
			want:    http.Header{"X-A": nil},
		},
		{
			name:    "58_Join",
			headers: http.Header{"X-A": {"sent"}},
			rules:   []rules.Rule{{Action: "set", Header: "X-A", Value: "rule", Append: true, Separator: ", "}},
			want:    http.Header{"X-A": {"sent, rule"}},
		},
		{
			name:    "58_Rename",
			headers: http.Header{"X-Old-A": {"1", "2"}, "X-Old-B": {"3"}},
			rules:   []rules.Rule{{Action: "move", HeaderRegex: "^X-Old-", ToHeader: "X-New"}},
			want:    http.Header{"X-New": {"1", "2", "3"}, "X-Old-A": nil, "X-Old-B": nil},
		},
		{
			name:    "18_ValueBeforeTheExistingOnes",
			headers: http.Header{"X-A": {"a,b"}},
			rules:   []rules.Rule{{Action: "replace", Header: "X-A", Pattern: "^", Replacement: "first,"}},
			want:    http.Header{"X-A": {"first,a,b"}},
		},
		{
			name:    "46_OtherHeaderBeforeTheExistingValue",
			headers: http.Header{"X-A": {"1.1.1.1"}, "X-B": {"2.2.2.2"}},
			rules: []rules.Rule{
				{Action: "move", Header: "X-A", ToHeader: "X-Previous"},
				{Action: "copy", Header: "X-B", ToHeader: "X-A"},
				{Action: "move", Header: "X-Previous", ToHeader: "X-A", Append: true, Separator: ","},
			},
			want: http.Header{"X-A": {"2.2.2.2,1.1.1.1"}, "X-B": {"2.2.2.2"}, "X-Previous": nil},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+"/Request", func(t *testing.T) {
			cfg := CreateConfig()
			cfg.OnRequest = rulesOn(rules.SetRequest, tt.rules)
			result := serveWithRules(t, cfg, newRulesRequest(tt.headers.Clone()), respondWith(nil))
			for name, values := range tt.want {
				assertHeader(t, "backend", result.backend, name, values...)
				assertHeader(t, "logged", result.logged, name, values...)
			}
		})
		t.Run(tt.name+"/Response", func(t *testing.T) {
			cfg := CreateConfig()
			cfg.OnResponse = rulesOn(rules.SetResponse, tt.rules)
			result := serveWithRules(t, cfg, newRulesRequest(nil), respondWith(tt.headers))
			for name, values := range tt.want {
				assertHeader(t, "client", result.client, name, values...)
			}
		})
	}
}

// rulesOn returns the rules with headerSet as the only header set that they use.
func rulesOn(headerSet string, configured []rules.Rule) []rules.Rule {
	completed := make([]rules.Rule, 0, len(configured))
	for _, rule := range configured {
		if rule.Action == rules.ActionCopy || rule.Action == rules.ActionMove {
			rule.From, rule.To = headerSet, headerSet
		} else {
			rule.Target = headerSet
		}
		completed = append(completed, rule)
	}
	return completed
}
