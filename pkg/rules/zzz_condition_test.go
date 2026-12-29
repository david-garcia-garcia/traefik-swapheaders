package rules

import (
	"net/http"
	"reflect"
	"testing"
)

func TestCondition_Holds(t *testing.T) {
	sets := HeaderSets{
		Original: NewHeaders(http.Header{"X-A": {"original"}}),
		Request:  NewHeaders(http.Header{"X-A": {"request"}, "Host": {"client.example"}}),
		Response: NewHeaders(http.Header{"Content-Type": {"text/html; charset=utf-8"}, "Set-Cookie": {"a=1", "b=2"}, "X-Empty": {""}}),
		Status:   503,
	}

	tests := []struct {
		name      string
		condition Condition
		want      bool
	}{
		{"StatusClass", Condition{From: "status", Pattern: "^5"}, true},
		{"OtherStatusClass", Condition{From: "status", Pattern: "^4"}, false},
		{"StatusList", Condition{From: "status", Pattern: "^(404|503)$"}, true},
		{"StatusNot", Condition{From: "status", Pattern: "^5", Not: true}, false},
		{"OtherStatusNot", Condition{From: "status", Pattern: "^2", Not: true}, true},
		{"HeaderMatches", Condition{From: "response", Header: "content-type", Pattern: "^text/html"}, true},
		{"HeaderDoesNotMatch", Condition{From: "response", Header: "Content-Type", Pattern: "^image/"}, false},
		{"PatternDependsOnTheCase", Condition{From: "response", Header: "Content-Type", Pattern: "HTML"}, false},
		{"AnyValueMatches", Condition{From: "response", Header: "Set-Cookie", Pattern: "^b="}, true},
		{"NotNeedsThatNoValueMatches", Condition{From: "response", Header: "Set-Cookie", Pattern: "^b=", Not: true}, false},
		{"Exists", Condition{From: "response", Header: "Set-Cookie"}, true},
		{"ExistsEmpty", Condition{From: "response", Header: "X-Empty"}, true},
		{"Missing", Condition{From: "response", Header: "X-Missing"}, false},
		{"MissingNot", Condition{From: "response", Header: "X-Missing", Not: true}, true},
		{"MissingWithPattern", Condition{From: "response", Header: "X-Missing", Pattern: ".*"}, false},
		{"MissingWithPatternNot", Condition{From: "response", Header: "X-Missing", Pattern: "a", Not: true}, true},
		{"Request", Condition{From: "request", Header: "X-A", Pattern: "^request$"}, true},
		{"OriginalRequest", Condition{From: "originalRequest", Header: "X-A", Pattern: "^original$"}, true},
		{"Host", Condition{From: "request", Header: "Host", Pattern: `\.example$`}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiled, err := compileCondition(OnResponse, tt.condition)
			if err != nil {
				t.Fatal(err)
			}
			if got := compiled.holds(sets); got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestList_When(t *testing.T) {
	mark := func(name string, conditions ...Condition) Rule {
		return Rule{Action: "set", Target: "response", Header: name, Value: "1", When: conditions}
	}
	failed := Condition{From: "status", Pattern: "^5"}
	html := Condition{From: "response", Header: "Content-Type", Pattern: "^text/html"}

	tests := []struct {
		name  string
		rules []Rule
		want  http.Header
	}{
		{"EveryConditionIsTrue", []Rule{mark("A", failed, html)}, http.Header{"Content-Type": {"text/html"}, "A": {"1"}}},
		{"OneConditionIsFalse", []Rule{mark("A", failed, Condition{From: "response", Header: "B"}), mark("C", Condition{From: "response", Header: "B"}, failed)}, http.Header{"Content-Type": {"text/html"}}},
		{"SeesTheEarlierRules", []Rule{mark("A"), mark("B", Condition{From: "response", Header: "A"})}, http.Header{"Content-Type": {"text/html"}, "A": {"1"}, "B": {"1"}}},
		{"SeesTheHeaderDeletedBefore", []Rule{{Action: "delete", Target: "response", Header: "Content-Type"}, mark("A", html)}, http.Header{}},
		{"EveryAction", []Rule{
			{Action: "delete", Target: "response", Header: "Content-Type", When: []Condition{{From: "status", Pattern: "^2"}}},
			{Action: "replace", Target: "response", Header: "Content-Type", Pattern: "html", Replacement: "plain", When: []Condition{{From: "status", Pattern: "^2"}}},
			{Action: "case", Target: "response", Header: "Content-Type", Value: "upper", When: []Condition{{From: "status", Pattern: "^2"}}},
			{Action: "copy", From: "response", To: "response", Header: "Content-Type", ToHeader: "A", When: []Condition{{From: "status", Pattern: "^2"}}},
			{Action: "move", From: "response", To: "response", Header: "Content-Type", ToHeader: "A", When: []Condition{{From: "status", Pattern: "^2"}}},
		}, http.Header{"Content-Type": {"text/html"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := http.Header{"Content-Type": {"text/html"}}
			compileForTest(t, OnResponse, tt.rules...).Apply(HeaderSets{Response: NewHeaders(response), Status: 500})
			if !reflect.DeepEqual(response, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, response)
			}
		})
	}
}

func TestList_UsesTheHeadersOfItsConditions(t *testing.T) {
	list := compileForTest(t, OnResponse, Rule{Action: "delete", Target: "response", Header: "A", When: []Condition{
		{From: "status", Pattern: "5"}, {From: "originalRequest", Header: "B"},
	}})
	if !list.Uses(SetOriginalRequest) || list.Uses(SetRequest) {
		t.Error("expected the list to use originalRequest, and not request")
	}
}

func TestList_OnlyIfMissing(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		rule    Rule
		want    http.Header
	}{
		{"SetMissing", http.Header{}, Rule{Action: "set", Target: "request", Header: "A", Value: "1"}, http.Header{"A": {"1"}}},
		{"SetExisting", http.Header{"A": {"x", "y"}}, Rule{Action: "set", Target: "request", Header: "a", Value: "1"}, http.Header{"A": {"x", "y"}}},
		{"SetExistingEmpty", http.Header{"A": {""}}, Rule{Action: "set", Target: "request", Header: "A", Value: "1"}, http.Header{"A": {""}}},
		{"CopyMissing", http.Header{"A": {"1", "2"}}, Rule{Action: "copy", From: "request", To: "request", Header: "A", ToHeader: "B"}, http.Header{"A": {"1", "2"}, "B": {"1", "2"}}},
		{"CopyExisting", http.Header{"A": {"1"}, "B": {"x"}}, Rule{Action: "copy", From: "request", To: "request", Header: "A", ToHeader: "B"}, http.Header{"A": {"1"}, "B": {"x"}}},
		{"MoveMissing", http.Header{"A": {"1"}}, Rule{Action: "move", From: "request", To: "request", Header: "A", ToHeader: "B"}, http.Header{"B": {"1"}}},
		{"MoveExistingChangesNothing", http.Header{"A": {"1"}, "B": {"x"}}, Rule{Action: "move", From: "request", To: "request", Header: "A", ToHeader: "B"}, http.Header{"A": {"1"}, "B": {"x"}}},
		{"CollectMissing", http.Header{"X-A": {"1"}, "X-B": {"2"}}, Rule{Action: "move", From: "request", To: "request", HeaderRegex: "^x-", ToHeader: "All"}, http.Header{"All": {"1", "2"}}},
		{"CollectIntoASelectedHeader", http.Header{"X-A": {"1"}, "X-B": {"2"}}, Rule{Action: "move", From: "request", To: "request", HeaderRegex: "^x-", ToHeader: "X-B"}, http.Header{"X-A": {"1"}, "X-B": {"2"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.rule.OnlyIfMissing = true
			compileForTest(t, OnRequest, tt.rule).Apply(HeaderSets{Request: NewHeaders(tt.headers)})
			if !reflect.DeepEqual(tt.headers, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, tt.headers)
			}
		})
	}
}

func TestList_OnlyIfMissingByRegexDecidesForEachHeader(t *testing.T) {
	request := http.Header{}
	response := http.Header{"X-A": {"new"}, "X-B": {"new"}}
	request["X-A"] = []string{"kept"}
	compileForTest(t, OnResponse, Rule{Action: "move", From: "response", To: "request", HeaderRegex: "^x-", OnlyIfMissing: true}).
		Apply(HeaderSets{Request: NewHeaders(request), Response: NewHeaders(response)})

	if want := (http.Header{"X-A": {"kept"}, "X-B": {"new"}}); !reflect.DeepEqual(request, want) {
		t.Errorf("expected request %v, got %v", want, request)
	}
	if want := (http.Header{"X-A": {"new"}}); !reflect.DeepEqual(response, want) {
		t.Errorf("expected response %v, got %v", want, response)
	}
}

// Every accepted replacement gives what it says, and no accepted group is lost.
func TestCompile_Groups(t *testing.T) {
	tests := []struct{ replacement, want string }{
		{"$1", "7"}, {"${1}abc", "7abc"}, {"$0", "v7-x"}, {"$1$2", "7x"}, {"$name", "x"}, {"${name}s", "xs"}, {"$2", "x"},
		{"$$5", "$5"}, {"$$1", "$1"}, {"$$$1", "$7"}, {"$", "$"}, {"5$ or $-", "5$ or $-"}, {"${1", "${1"}, {"{1}", "{1}"}, {"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.replacement, func(t *testing.T) {
			headers := http.Header{"A": {"v7-x"}}
			compileForTest(t, OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: `^v(\d)-(?P<name>\w)$`, Replacement: tt.replacement}).
				Apply(HeaderSets{Request: NewHeaders(headers)})
			if got := headers["A"][0]; got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

// Generated values are planned as another field, so value has to stay literal and the name free.
func TestCompile_ValueIsLiteral(t *testing.T) {
	for _, value := range []string{"${path}", "{uuid}", "$1", "{{ .Path }}", "%REQ(:PATH)%"} {
		headers := http.Header{}
		compileForTest(t, OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: value}).
			Apply(HeaderSets{Request: NewHeaders(headers)})
		if got := headers["A"][0]; got != value {
			t.Errorf("expected %q, got %q", value, got)
		}
	}
}
