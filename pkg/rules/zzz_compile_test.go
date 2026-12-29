package rules

import (
	"io"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// deleteWhen returns a valid rule with these conditions.
func deleteWhen(conditions ...Condition) Rule {
	return Rule{Action: "delete", Target: "request", Header: "A", When: conditions}
}

func TestCompile_RejectsInvalidRules(t *testing.T) {
	tests := []struct {
		name  string
		phase Phase
		rule  Rule
		want  string
	}{
		{"NoAction", OnRequest, Rule{Target: "request", Header: "A"}, `unknown action ""`},
		{"UnknownAction", OnRequest, Rule{Action: "del", Target: "request", Header: "A"}, `unknown action "del"`},
		{"ActionInOtherCase", OnRequest, Rule{Action: "Delete", Target: "request", Header: "A"}, `unknown action "Delete"`},
		{"UnknownFields", OnRequest, Rule{Action: "delete", Header: "A", Unknown: map[string]interface{}{"tarjet": "request", "extra": 1}}, "unknown fields: extra, tarjet"},

		{"SetWithoutTarget", OnRequest, Rule{Action: "set", Header: "A", Value: "1"}, "set needs target"},
		{"SetWithoutValue", OnRequest, Rule{Action: "set", Target: "request", Header: "A"}, "set needs value"},
		{"SetWithRegex", OnRequest, Rule{Action: "set", Target: "request", HeaderRegex: "a", Value: "1"}, "set needs header, not headerRegex"},
		{"SetWithFrom", OnRequest, Rule{Action: "set", Target: "request", From: "request", Header: "A", Value: "1"}, "set does not use from"},
		{"SetWithToHeader", OnRequest, Rule{Action: "set", Target: "request", ToHeader: "B", Header: "A", Value: "1"}, "set does not use toHeader"},
		{"DeleteWithoutTarget", OnRequest, Rule{Action: "delete", Header: "A"}, "delete needs target"},
		{"DeleteWithValue", OnRequest, Rule{Action: "delete", Target: "request", Header: "A", Value: "1"}, "delete does not use value"},
		{"DeleteWithAppend", OnRequest, Rule{Action: "delete", Target: "request", Header: "A", Append: true}, "delete does not use append"},
		{"ReplaceWithoutPattern", OnRequest, Rule{Action: "replace", Target: "request", Header: "A"}, "replace needs pattern"},
		{"ReplaceWithValue", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "a", Value: "1"}, "replace does not use value"},
		{"CaseWithoutValue", OnRequest, Rule{Action: "case", Target: "request", Header: "A"}, "case needs value"},
		{"CaseUnknown", OnRequest, Rule{Action: "case", Target: "request", Header: "A", Value: "title"}, `unknown case "title"`},
		{"CaseWithReplacement", OnRequest, Rule{Action: "case", Target: "request", Header: "A", Value: "lower", Replacement: "x"}, "case does not use replacement"},
		{"CopyWithoutFrom", OnResponse, Rule{Action: "copy", To: "request", Header: "A"}, "copy needs from"},
		{"MoveWithoutTo", OnResponse, Rule{Action: "move", From: "response", Header: "A"}, "move needs to"},
		{"MoveWithTarget", OnResponse, Rule{Action: "move", Target: "request", From: "response", To: "request", Header: "A"}, "move does not use target"},
		{"CopyWithPattern", OnResponse, Rule{Action: "copy", From: "response", To: "request", Header: "A", Pattern: "x"}, "copy does not use pattern"},

		{"NoHeader", OnRequest, Rule{Action: "delete", Target: "request"}, "either header or headerRegex"},
		{"BothHeaders", OnRequest, Rule{Action: "delete", Target: "request", Header: "A", HeaderRegex: "a"}, "either header or headerRegex"},
		{"InvalidHeaderName", OnRequest, Rule{Action: "delete", Target: "request", Header: "X Bad"}, `header "X Bad" is not a valid header name`},
		{"InvalidToHeaderName", OnRequest, Rule{Action: "move", From: "request", To: "request", Header: "A", ToHeader: "B:"}, `toHeader "B:" is not a valid header name`},
		{"InvalidHeaderRegex", OnRequest, Rule{Action: "delete", Target: "request", HeaderRegex: "("}, `invalid headerRegex "("`},
		{"InvalidPattern", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "["}, `invalid pattern "["`},
		{"LineBreakInValue", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1\r\nB: 2"}, "line breaks"},
		{"CarriageReturnInValue", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1\r"}, "line breaks"},
		{"NullInValue", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1\x00"}, "line breaks"},
		{"LineBreakInReplacement", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "a", Replacement: "\n"}, "line breaks"},
		{"LineBreakInSeparator", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1", Append: true, Separator: "\n"}, "line breaks"},
		{"SeparatorWithoutAppend", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1", Separator: ","}, "separator needs append"},

		{"UnknownTarget", OnRequest, Rule{Action: "delete", Target: "Request", Header: "A"}, `unknown header set "Request"`},
		{"UnknownFrom", OnResponse, Rule{Action: "copy", From: "backend", To: "request", Header: "A"}, `unknown header set "backend"`},
		{"ResponseTargetInOnRequest", OnRequest, Rule{Action: "set", Target: "response", Header: "A", Value: "1"}, "the response does not exist yet"},
		{"ResponseSourceInOnRequest", OnRequest, Rule{Action: "copy", From: "response", To: "request", Header: "A"}, "the response does not exist yet"},
		{"ResponseDestinationInOnRequest", OnRequest, Rule{Action: "copy", From: "request", To: "response", Header: "A"}, "the response does not exist yet"},
		{"DeleteFromOriginal", OnRequest, Rule{Action: "delete", Target: "originalRequest", Header: "A"}, "originalRequest is read-only"},
		{"CopyToOriginal", OnResponse, Rule{Action: "copy", From: "response", To: "originalRequest", Header: "A"}, "originalRequest is read-only"},
		{"MoveFromOriginal", OnResponse, Rule{Action: "move", From: "originalRequest", To: "response", Header: "A"}, "originalRequest is read-only"},
		{"MoveToItself", OnRequest, Rule{Action: "move", From: "request", To: "request", Header: "A"}, "needs a different toHeader"},
		{"CopyToSameName", OnRequest, Rule{Action: "copy", From: "request", To: "request", Header: "x-a", ToHeader: "X-A"}, "needs a different toHeader"},

		{"SetResponseHost", OnResponse, Rule{Action: "set", Target: "response", Header: "host", Value: "a"}, "a response has no Host"},
		{"CopyHostToResponseHost", OnResponse, Rule{Action: "copy", From: "request", To: "response", Header: "Host"}, "a response has no Host"},
		{"CopyResponseHost", OnResponse, Rule{Action: "copy", From: "response", To: "request", Header: "Host", ToHeader: "A"}, "a response has no Host"},
		{"AppendToHost", OnRequest, Rule{Action: "set", Target: "request", Header: "Host", Value: "a", Append: true}, "only one Host"},
		{"AppendCopyToHost", OnRequest, Rule{Action: "copy", From: "request", To: "request", Header: "A", ToHeader: "Host", Append: true}, "only one Host"},
		{"SetRequestHostInOnResponse", OnResponse, Rule{Action: "set", Target: "request", Header: "Host", Value: "a"}, "no effect in onResponse"},
		{"MoveRequestHostInOnResponse", OnResponse, Rule{Action: "move", From: "request", To: "response", Header: "Host", ToHeader: "A"}, "no effect in onResponse"},
		{"GroupFollowedByText", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "(a)", Replacement: "$1abc"}, "replacement uses $1abc, which is not a group"},
		{"GroupThatDoesNotExist", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "(a)", Replacement: "$1-$2"}, "replacement uses $2, which is not a group"},
		{"DollarSign", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "free", Replacement: "$5"}, "replacement uses $5, which is not a group"},
		{"UnknownNamedGroup", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "(?P<id>a)", Replacement: "${other}"}, "replacement uses ${other}, which is not a group"},
		{"GroupWithLeadingZero", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "(a)", Replacement: "$01"}, "replacement uses $01, which is not a group"},
		{"OnlyIfMissingWithAppend", OnRequest, Rule{Action: "set", Target: "request", Header: "A", Value: "1", Append: true, OnlyIfMissing: true}, "onlyIfMissing cannot be used with append"},
		{"DeleteWithOnlyIfMissing", OnRequest, Rule{Action: "delete", Target: "request", Header: "A", OnlyIfMissing: true}, "delete does not use onlyIfMissing"},

		{"WhenWithoutFrom", OnRequest, deleteWhen(Condition{Header: "B"}), "when[0]: needs from"},
		{"WhenUnknownFrom", OnRequest, deleteWhen(Condition{From: "path", Pattern: "a"}), `when[0]: unknown from "path"`},
		{"WhenUnknownFields", OnRequest, deleteWhen(Condition{From: "request", Header: "B", Unknown: map[string]interface{}{"value": "1"}}), "when[0]: unknown fields: value"},
		{"WhenWithoutHeader", OnRequest, deleteWhen(Condition{From: "request", Pattern: "a"}), "when[0]: needs header"},
		{"WhenInvalidHeader", OnRequest, deleteWhen(Condition{From: "request", Header: "a b"}), `when[0]: header "a b" is not a valid header name`},
		{"WhenInvalidPattern", OnRequest, deleteWhen(Condition{From: "request", Header: "B", Pattern: "("}), `when[0]: invalid pattern "("`},
		{"WhenStatusTooEarly", OnRequest, deleteWhen(Condition{From: "status", Pattern: "5"}), "when[0]: the response does not exist yet"},
		{"WhenResponseTooEarly", OnRequest, deleteWhen(Condition{From: "response", Header: "B"}), "when[0]: the response does not exist yet"},
		{"WhenStatusWithHeader", OnResponse, deleteWhen(Condition{From: "status", Header: "B", Pattern: "5"}), "when[0]: status does not use header"},
		{"WhenStatusWithoutPattern", OnResponse, deleteWhen(Condition{From: "status"}), "when[0]: status needs pattern"},
		{"WhenResponseHost", OnResponse, deleteWhen(Condition{From: "response", Header: "host"}), "when[0]: a response has no Host"},
		{"SecondWhen", OnRequest, deleteWhen(Condition{From: "request", Header: "B"}, Condition{From: "request"}), "when[1]: needs header"},
		{"WriteRequestHostInOnResponse", OnResponse, Rule{Action: "copy", From: "response", To: "request", Header: "A", ToHeader: "HOST"}, "no effect in onResponse"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid := Rule{Action: "delete", Target: "request", Header: "Valid"}
			_, err := Compile(tt.phase, []Rule{valid, tt.rule}, newTestLogger())
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("expected %q in the error, got %q", tt.want, err)
			}
			if prefix := string(tt.phase) + "[1]: "; !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("expected the error to start with %q, got %q", prefix, err)
			}
		})
	}
}

func TestCompile_AcceptsValidRules(t *testing.T) {
	tests := []struct {
		name  string
		phase Phase
		rule  Rule
	}{
		{"SetRequestInOnResponse", OnResponse, Rule{Action: "set", Target: "request", Header: "A", Value: "1"}},
		{"DeleteRequestInOnResponse", OnResponse, Rule{Action: "delete", Target: "request", HeaderRegex: "a"}},
		{"EmptyReplacement", OnRequest, Rule{Action: "replace", Target: "request", Header: "A", Pattern: "a"}},
		{"CopyFromOriginalInOnRequest", OnRequest, Rule{Action: "copy", From: "originalRequest", To: "request", Header: "A"}},
		{"CopyHostToOtherResponseHeader", OnResponse, Rule{Action: "copy", From: "request", To: "response", Header: "Host", ToHeader: "X-Host"}},
		{"WriteHostInOnRequest", OnRequest, Rule{Action: "copy", From: "request", To: "request", Header: "A", ToHeader: "Host"}},
		{"RegexToOneHeaderOfTheSameSet", OnRequest, Rule{Action: "move", From: "request", To: "request", HeaderRegex: "^x-", ToHeader: "X-All"}},
		{"WhenRequestHost", OnResponse, deleteWhen(Condition{From: "request", Header: "Host", Pattern: "^a"})},
		{"WhenOriginalRequestInOnRequest", OnRequest, deleteWhen(Condition{From: "originalRequest", Header: "B", Not: true})},
		{"SymbolsInHeaderName", OnRequest, Rule{Action: "delete", Target: "request", Header: "a!#$%&'*+-.^_`|~9"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Compile(tt.phase, []Rule{tt.rule}, newTestLogger()); err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestForgeableRules(t *testing.T) {
	logOne := Rule{Action: "copy", From: "response", To: "request", Header: "X-App-User"}
	logRegex := Rule{Action: "move", From: "response", To: "request", HeaderRegex: "^x-app-"}
	logRenamed := Rule{Action: "move", From: "response", To: "request", HeaderRegex: "^x-app-", ToHeader: "X-Log"}
	deleteRequest := func(rule Rule) []Rule {
		rule.Action, rule.Target = "delete", "request"
		return []Rule{rule}
	}

	tests := []struct {
		name       string
		onRequest  []Rule
		onResponse Rule
		forgeable  bool
	}{
		{"NoDelete", nil, logOne, true},
		{"SameName", deleteRequest(Rule{Header: "x-app-user"}), logOne, false},
		{"OtherName", deleteRequest(Rule{Header: "X-Other"}), logOne, true},
		{"RegexThatSelectsTheName", deleteRequest(Rule{HeaderRegex: "^x-app-"}), logOne, false},
		{"SameRegex", deleteRequest(Rule{HeaderRegex: "^x-app-"}), logRegex, false},
		{"OtherRegex", deleteRequest(Rule{HeaderRegex: "^x-app-user"}), logRegex, true},
		{"NameDoesNotCoverRegex", deleteRequest(Rule{Header: "X-App-User"}), logRegex, true},
		{"RenamedNeedsTheNewName", deleteRequest(Rule{HeaderRegex: "^x-app-"}), logRenamed, true},
		{"RenamedWithTheNewName", deleteRequest(Rule{Header: "X-Log"}), logRenamed, false},
		{"MovedAway", []Rule{{Action: "move", From: "request", To: "request", Header: "X-App-User", ToHeader: "X-Client-User"}}, logOne, false},
		{"DeletedOnlySometimes", deleteRequest(Rule{Header: "X-App-User", When: []Condition{{From: "request", Header: "A"}}}), logOne, true},
		{"MovedOnlySometimes", []Rule{{Action: "move", From: "request", To: "request", Header: "X-App-User", ToHeader: "X-Client-User", OnlyIfMissing: true}}, logOne, true},
		{"CopiedOnly", []Rule{{Action: "copy", From: "request", To: "request", Header: "X-App-User", ToHeader: "X-Client-User"}}, logOne, true},
		{"ResponseToResponse", nil, Rule{Action: "copy", From: "response", To: "response", Header: "A", ToHeader: "B"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			onRequest, err := Compile(OnRequest, tt.onRequest, newTestLogger())
			if err != nil {
				t.Fatal(err)
			}
			onResponse, err := Compile(OnResponse, []Rule{tt.onResponse}, newTestLogger())
			if err != nil {
				t.Fatal(err)
			}

			var want []string
			if tt.forgeable {
				want = []string{"onResponse[0]"}
			}
			if got := ForgeableRules(onRequest, onResponse); !reflect.DeepEqual(got, want) {
				t.Errorf("expected %v, got %v", want, got)
			}
		})
	}
}
