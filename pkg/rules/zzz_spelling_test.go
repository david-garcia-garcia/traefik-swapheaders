package rules

import (
	"net/http"
	"reflect"
	"testing"
)

// Other middlewares can write names that are not canonical, such as the headerField of basicAuth.
func TestList_NamesThatAreNotCanonical(t *testing.T) {
	const canonical, other = "X-Webauth-User", "X-WebAuth-User"
	untouched := http.Header{other: {"a"}}

	tests := []struct {
		name    string
		rule    Rule
		headers http.Header
		want    http.Header
	}{
		{"Delete", Rule{Action: ActionDelete, Header: other}, http.Header{other: {"a"}, canonical: {"b"}, "X-B": {"1"}}, http.Header{"X-B": {"1"}}},
		{"DeleteRegex", Rule{Action: ActionDelete, HeaderRegex: "^x-webauth-user$"}, http.Header{other: {"a"}, canonical: {"b"}}, http.Header{}},
		{"Set", Rule{Action: ActionSet, Header: other, Value: "new"}, http.Header{other: {"a"}}, http.Header{canonical: {"new"}}},
		{"SetAppend", Rule{Action: ActionSet, Header: other, Value: "new", Append: true}, http.Header{other: {"a"}, canonical: {"b"}}, http.Header{canonical: {"b", "a", "new"}}},
		{"SetJoin", Rule{Action: ActionSet, Header: other, Value: "new", Append: true, Separator: ","}, http.Header{other: {"a"}}, http.Header{canonical: {"a,new"}}},
		{"SetOnlyIfMissing", Rule{Action: ActionSet, Header: other, Value: "new", OnlyIfMissing: true}, untouched, untouched},
		{"Replace", Rule{Action: ActionReplace, Header: other, Pattern: "a", Replacement: "z"}, http.Header{other: {"a"}, "x-webauth-user": {"aa"}}, http.Header{canonical: {"z", "zz"}}},
		{"Case", Rule{Action: ActionCase, HeaderRegex: "webauth", Value: caseUpper}, http.Header{other: {"a"}}, http.Header{canonical: {"A"}}},
		{"NotSelected", Rule{Action: ActionDelete, Header: "X-B"}, untouched, untouched},
		{"ConditionExists", Rule{Action: ActionSet, Header: "X-B", Value: "1", When: []Condition{{From: SetRequest, Header: other}}}, http.Header{other: {"a"}}, http.Header{other: {"a"}, "X-B": {"1"}}},
		{"ConditionMissing", Rule{Action: ActionSet, Header: "X-B", Value: "1", When: []Condition{{From: SetRequest, Header: other, Not: true}}}, untouched, untouched},
		{"ConditionPattern", Rule{Action: ActionDelete, Header: "X-B", When: []Condition{{From: SetRequest, Header: other, Pattern: "^a$"}}}, http.Header{other: {"a"}, "X-B": {"1"}}, http.Header{other: {"a"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.rule.Target = SetRequest
			headers := tt.headers.Clone()
			compileForTest(t, OnRequest, tt.rule).Apply(HeaderSets{Request: NewHeaders(headers)})
			if !reflect.DeepEqual(headers, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, headers)
			}
		})
	}

	t.Run("Move", func(t *testing.T) {
		request, response := http.Header{}, http.Header{other: {"a"}, canonical: {"b"}}
		compileForTest(t, OnResponse, Rule{Action: ActionMove, From: SetResponse, To: SetRequest, Header: other}).
			Apply(HeaderSets{Request: NewHeaders(request), Response: NewHeaders(response)})
		if want := (http.Header{canonical: {"b", "a"}}); !reflect.DeepEqual(request, want) || len(response) != 0 {
			t.Errorf("expected the request to get %v, got %v and %v", want, request, response)
		}
	})
}

func TestHeaders_ApplyChangesToNamesThatAreNotCanonical(t *testing.T) {
	recorded := NewRecordedHeaders(http.Header{"X-Deleted": {"1"}})
	recorded.remove("X-Deleted")
	recorded.set("X-Set", []string{"new"})
	recorded.add("X-Added", []string{"new"})

	destination := http.Header{"X-DELETED": {"1"}, "X-SET": {"1"}, "X-ADDED": {"1"}, "X-OTHER": {"1"}}
	recorded.ApplyChanges(destination)
	want := http.Header{"X-Set": {"new"}, "X-Added": {"1", "new"}, "X-OTHER": {"1"}}
	if !reflect.DeepEqual(destination, want) {
		t.Errorf("expected %v, got %v", want, destination)
	}
}
