package rules

import (
	"bytes"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func compileForTest(t *testing.T, phase Phase, configured ...Rule) *List {
	t.Helper()
	list, err := Compile(phase, configured, newTestLogger())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestList_ApplyOnOneSet(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		rules   []Rule
		want    http.Header
	}{
		{
			name:  "SetCreates",
			rules: []Rule{{Action: "set", Target: "request", Header: "x-new", Value: "1"}},
			want:  http.Header{"X-New": {"1"}},
		},
		{
			name:    "SetOverwritesEveryValue",
			headers: http.Header{"A": {"1", "2"}},
			rules:   []Rule{{Action: "set", Target: "request", Header: "a", Value: "3"}},
			want:    http.Header{"A": {"3"}},
		},
		{
			name:    "SetAppends",
			headers: http.Header{"A": {"1"}},
			rules:   []Rule{{Action: "set", Target: "request", Header: "A", Value: "2", Append: true}},
			want:    http.Header{"A": {"1", "2"}},
		},
		{
			name:    "SetJoinsEveryValue",
			headers: http.Header{"A": {"1", "2"}},
			rules:   []Rule{{Action: "set", Target: "request", Header: "A", Value: "3", Append: true, Separator: ", "}},
			want:    http.Header{"A": {"1, 2, 3"}},
		},
		{
			name:  "SetJoinsWithoutPreviousValue",
			rules: []Rule{{Action: "set", Target: "request", Header: "A", Value: "3", Append: true, Separator: ","}},
			want:  http.Header{"A": {"3"}},
		},
		{
			name:    "DeleteByNameInAnyCase",
			headers: http.Header{"X-App": {"1", "2"}, "X-App-Other": {"3"}},
			rules:   []Rule{{Action: "delete", Target: "request", Header: "x-APP"}},
			want:    http.Header{"X-App-Other": {"3"}},
		},
		{
			name:    "DeleteByRegexInAnyCase",
			headers: http.Header{"X-App-One": {"1"}, "X-App-Two": {"2"}, "My-X-App-": {"3"}},
			rules:   []Rule{{Action: "delete", Target: "request", HeaderRegex: "^X-APP-"}},
			want:    http.Header{"My-X-App-": {"3"}},
		},
		{
			name:    "RegexIsNotAnchored",
			headers: http.Header{"Cookie": {"1"}, "Set-Cookie": {"2"}, "Other": {"3"}},
			rules:   []Rule{{Action: "delete", Target: "request", HeaderRegex: "cookie"}},
			want:    http.Header{"Other": {"3"}},
		},
		{
			name:    "DeleteHostByName",
			headers: http.Header{"Host": {"a"}, "A": {"1"}},
			rules:   []Rule{{Action: "delete", Target: "request", Header: "host"}},
			want:    http.Header{"A": {"1"}},
		},
		{
			name:    "RegexNeverSelectsHost",
			headers: http.Header{"Host": {"a"}, "A": {"1"}},
			rules:   []Rule{{Action: "delete", Target: "request", HeaderRegex: ".*"}},
			want:    http.Header{"Host": {"a"}},
		},
		{
			name:    "ReplaceWithGroupsInEveryValueAndMatch",
			headers: http.Header{"A": {"X-12-Test;X-34-Prod", "X-5-Dev", "other"}},
			rules:   []Rule{{Action: "replace", Target: "request", Header: "A", Pattern: `X-(\d+)-(\w+)`, Replacement: "Y-${2}-$1"}},
			want:    http.Header{"A": {"Y-Test-12;Y-Prod-34", "Y-Dev-5", "other"}},
		},
		{
			name:    "ReplaceByRegexRemovesMatch",
			headers: http.Header{"X-A": {"secret=1;b"}, "X-B": {"secret=2"}, "C": {"secret=3"}},
			rules:   []Rule{{Action: "replace", Target: "request", HeaderRegex: "^x-", Pattern: `secret=\d;?`}},
			want:    http.Header{"X-A": {"b"}, "X-B": {""}, "C": {"secret=3"}},
		},
		{
			name:    "ReplaceIsCaseSensitive",
			headers: http.Header{"A": {"Foo foo"}},
			rules:   []Rule{{Action: "replace", Target: "request", Header: "A", Pattern: "foo", Replacement: "bar"}},
			want:    http.Header{"A": {"Foo bar"}},
		},
		{
			name:    "CaseLower",
			headers: http.Header{"X-A": {"ACME-Ñ", "Two"}, "B": {"KEEP"}},
			rules:   []Rule{{Action: "case", Target: "request", HeaderRegex: "^x-", Value: "lower"}},
			want:    http.Header{"X-A": {"acme-ñ", "two"}, "B": {"KEEP"}},
		},
		{
			name:    "CaseUpper",
			headers: http.Header{"A": {"acme"}},
			rules:   []Rule{{Action: "case", Target: "request", Header: "A", Value: "upper"}},
			want:    http.Header{"A": {"ACME"}},
		},
		{
			name:    "MoveRenamesKeepingEveryValue",
			headers: http.Header{"Old": {"1", "2"}, "New": {"stale"}},
			rules:   []Rule{{Action: "move", From: "request", To: "request", Header: "Old", ToHeader: "New"}},
			want:    http.Header{"New": {"1", "2"}},
		},
		{
			name:    "CopyKeepsTheSource",
			headers: http.Header{"Old": {"1", "2"}},
			rules:   []Rule{{Action: "copy", From: "request", To: "request", Header: "Old", ToHeader: "New"}},
			want:    http.Header{"Old": {"1", "2"}, "New": {"1", "2"}},
		},
		{
			name:    "MoveCollectsByRegexInNameOrder",
			headers: http.Header{"X-T-B": {"2", "3"}, "X-T-A": {"1"}, "Y": {"4"}},
			rules:   []Rule{{Action: "move", From: "request", To: "request", HeaderRegex: "^x-t-", ToHeader: "X-All"}},
			want:    http.Header{"X-All": {"1", "2", "3"}, "Y": {"4"}},
		},
		{
			name:    "MoveCollectsAndJoins",
			headers: http.Header{"X-T-B": {"2"}, "X-T-A": {"1"}, "All": {"0"}},
			rules:   []Rule{{Action: "move", From: "request", To: "request", HeaderRegex: "^x-t-", ToHeader: "All", Append: true, Separator: "|"}},
			want:    http.Header{"All": {"0|1|2"}},
		},
		{
			name:    "MoveCollectsIntoASelectedHeader",
			headers: http.Header{"X-T-A": {"1"}, "X-T-All": {"0"}},
			rules:   []Rule{{Action: "move", From: "request", To: "request", HeaderRegex: "^x-t-", ToHeader: "X-T-All"}},
			want:    http.Header{"X-T-All": {"1", "0"}},
		},
		{
			name:    "HostToOtherHeader",
			headers: http.Header{"Host": {"example.com"}},
			rules:   []Rule{{Action: "copy", From: "request", To: "request", Header: "host", ToHeader: "X-Host"}},
			want:    http.Header{"Host": {"example.com"}, "X-Host": {"example.com"}},
		},
		{
			name:    "MissingSourceDoesNothing",
			headers: http.Header{"New": {"kept"}},
			rules: []Rule{
				{Action: "copy", From: "request", To: "request", Header: "Missing", ToHeader: "New"},
				{Action: "move", From: "request", To: "request", HeaderRegex: "^missing", ToHeader: "New"},
				{Action: "delete", Target: "request", Header: "Missing"},
				{Action: "replace", Target: "request", Header: "Missing", Pattern: "a", Replacement: "b"},
				{Action: "case", Target: "request", Header: "Missing", Value: "upper"},
			},
			want: http.Header{"New": {"kept"}},
		},
		{
			name:    "WrittenOrder",
			headers: http.Header{},
			rules: []Rule{
				{Action: "set", Target: "request", Header: "A", Value: "one"},
				{Action: "delete", Target: "request", Header: "A"},
				{Action: "set", Target: "request", Header: "A", Value: "two"},
				{Action: "case", Target: "request", Header: "A", Value: "upper"},
				{Action: "replace", Target: "request", Header: "A", Pattern: "TWO", Replacement: "three"},
			},
			want: http.Header{"A": {"three"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := tt.headers
			if headers == nil {
				headers = http.Header{}
			}
			compileForTest(t, OnRequest, tt.rules...).Apply(HeaderSets{Request: NewHeaders(headers)})
			if !reflect.DeepEqual(headers, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, headers)
			}
		})
	}
}

func TestList_ApplyBetweenSets(t *testing.T) {
	tests := []struct {
		name         string
		rule         Rule
		wantRequest  http.Header
		wantResponse http.Header
	}{
		{
			name:         "MoveResponseToRequest",
			rule:         Rule{Action: "move", From: "response", To: "request", HeaderRegex: "^x-"},
			wantRequest:  http.Header{"X-A": {"response"}},
			wantResponse: http.Header{},
		},
		{
			name:         "CopyResponseToRequestAppending",
			rule:         Rule{Action: "copy", From: "response", To: "request", Header: "X-A", Append: true},
			wantRequest:  http.Header{"X-A": {"request", "response"}},
			wantResponse: http.Header{"X-A": {"response"}},
		},
		{
			name:         "CopyRequestToResponse",
			rule:         Rule{Action: "copy", From: "request", To: "response", Header: "X-A"},
			wantRequest:  http.Header{"X-A": {"request"}},
			wantResponse: http.Header{"X-A": {"request"}},
		},
		{
			name:         "CopyOriginalToResponse",
			rule:         Rule{Action: "copy", From: "originalRequest", To: "response", Header: "X-A"},
			wantRequest:  http.Header{"X-A": {"request"}},
			wantResponse: http.Header{"X-A": {"original"}},
		},
		{
			name:         "CopyOriginalToRequest",
			rule:         Rule{Action: "copy", From: "originalRequest", To: "request", Header: "X-A", ToHeader: "X-B"},
			wantRequest:  http.Header{"X-A": {"request"}, "X-B": {"original"}},
			wantResponse: http.Header{"X-A": {"response"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := http.Header{"X-A": {"original"}}
			request := http.Header{"X-A": {"request"}}
			response := http.Header{"X-A": {"response"}}
			compileForTest(t, OnResponse, tt.rule).Apply(HeaderSets{
				Original: NewHeaders(original), Request: NewHeaders(request), Response: NewHeaders(response),
			})

			if !reflect.DeepEqual(request, tt.wantRequest) {
				t.Errorf("expected request %v, got %v", tt.wantRequest, request)
			}
			if !reflect.DeepEqual(response, tt.wantResponse) {
				t.Errorf("expected response %v, got %v", tt.wantResponse, response)
			}
			if want := (http.Header{"X-A": {"original"}}); !reflect.DeepEqual(original, want) {
				t.Errorf("expected the original request to stay %v, got %v", want, original)
			}
		})
	}
}

func TestList_CopiedValuesAreNotShared(t *testing.T) {
	request := http.Header{"A": {"1", "2"}}
	response := http.Header{}
	compileForTest(t, OnResponse, Rule{Action: "copy", From: "request", To: "response", Header: "A"}).
		Apply(HeaderSets{Request: NewHeaders(request), Response: NewHeaders(response)})

	response["A"][0] = "changed"
	if request["A"][0] != "1" {
		t.Error("expected the request to keep its own values")
	}
}

func TestList_ApplyInformational(t *testing.T) {
	list := compileForTest(t, OnResponse,
		Rule{Action: "set", Target: "response", Header: "Added", Value: "1"},
		Rule{Action: "replace", Target: "response", Header: "Token", Pattern: "secret", Replacement: "***"},
		Rule{Action: "copy", From: "response", To: "request", Header: "Token"},
		Rule{Action: "delete", Target: "response", Header: "Deleted"},
		Rule{Action: "move", From: "response", To: "request", Header: "Moved"},
		Rule{Action: "delete", Target: "request", Header: "Kept"},
	)
	request := http.Header{"Kept": {"1"}}
	response := http.Header{"Link": {"a"}, "Token": {"secret"}, "Deleted": {"1"}, "Moved": {"1"}}
	before := list.ApplyInformational(HeaderSets{Request: NewHeaders(request)}, response)

	if want := (http.Header{"Link": {"a"}, "Token": {"***"}}); !reflect.DeepEqual(response, want) {
		t.Errorf("expected response %v, got %v", want, response)
	}
	if want := (http.Header{"Kept": {"1"}}); !reflect.DeepEqual(request, want) {
		t.Errorf("expected the request to stay %v, got %v", want, request)
	}
	if want := (http.Header{"Link": {"a"}, "Token": {"secret"}, "Deleted": {"1"}, "Moved": {"1"}}); !reflect.DeepEqual(before, want) {
		t.Errorf("expected the previous headers %v, got %v", want, before)
	}
}

func TestHeaders_ApplyChanges(t *testing.T) {
	// What later middlewares left, which the recorded set does not know about
	destination := func() http.Header { return http.Header{"A": {"later"}, "Other": {"kept"}} }

	tests := []struct {
		name   string
		change func(*Headers)
		want   http.Header
	}{
		{"Nothing", func(*Headers) {}, http.Header{"A": {"later"}, "Other": {"kept"}}},
		{"Set", func(h *Headers) { h.set("A", []string{"1"}) }, http.Header{"A": {"1"}, "Other": {"kept"}}},
		{"Add", func(h *Headers) { h.add("A", []string{"1"}); h.add("A", []string{"2"}) }, http.Header{"A": {"later", "1", "2"}, "Other": {"kept"}}},
		{"Remove", func(h *Headers) { h.remove("A") }, http.Header{"Other": {"kept"}}},
		{"SetThenAdd", func(h *Headers) { h.set("A", []string{"1"}); h.add("A", []string{"2"}) }, http.Header{"A": {"1", "2"}, "Other": {"kept"}}},
		{"RemoveThenAdd", func(h *Headers) { h.remove("A"); h.add("A", []string{"1"}) }, http.Header{"A": {"1"}, "Other": {"kept"}}},
		{"AddThenRemove", func(h *Headers) { h.add("A", []string{"1"}); h.remove("A") }, http.Header{"Other": {"kept"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headers := NewRecordedHeaders(http.Header{"A": {"before"}})
			tt.change(headers)
			got := destination()
			headers.ApplyChanges(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestList_LogsAppliedRulesWithoutValues(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug}))
	list, err := Compile(OnRequest, []Rule{
		{Action: "delete", Target: "request", Header: "Missing"},
		{Action: "delete", Target: "request", Header: "Authorization"},
	}, logger)
	if err != nil {
		t.Fatal(err)
	}

	list.Apply(HeaderSets{Request: NewHeaders(http.Header{"Authorization": {"secret"}}), Path: "/logged/path"})
	logged := output.String()
	if !strings.Contains(logged, "onRequest[1]") || !strings.Contains(logged, "Authorization") || !strings.Contains(logged, "/logged/path") {
		t.Errorf("expected the applied rule, its header and the path, got %q", logged)
	}
	if strings.Contains(logged, "onRequest[0]") || strings.Contains(logged, "secret") {
		t.Errorf("expected neither rules without effect nor values, got %q", logged)
	}
}
