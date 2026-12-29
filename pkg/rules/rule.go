// Package rules validates the header rules of the configuration and applies them to header sets.
package rules

// Actions that a rule can do.
const (
	ActionSet     = "set"
	ActionDelete  = "delete"
	ActionReplace = "replace"
	ActionCase    = "case"
	ActionCopy    = "copy"
	ActionMove    = "move"
)

// Header sets that a rule can use.
const (
	// SetRequest is the request as left by the rules that already ran.
	SetRequest = "request"
	// SetResponse is the response that is about to be sent.
	SetResponse = "response"
	// SetOriginalRequest is the request as it reached the plugin. It is read-only.
	SetOriginalRequest = "originalRequest"
)

// Values of a case rule.
const (
	caseLower = "lower"
	caseUpper = "upper"
)

// Rule is one header rule of the configuration.
type Rule struct {
	// Action is what the rule does.
	Action string `json:"action,omitempty"`

	// Target is the header set changed by set, delete, replace and case.
	Target string `json:"target,omitempty"`
	// From and To are the header sets read and written by copy and move.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`

	// Header selects one header by name, and HeaderRegex every header whose name matches.
	// Neither depends on the case. Only Header can select Host.
	Header      string `json:"header,omitempty"`
	HeaderRegex string `json:"headerRegex,omitempty"`
	// ToHeader is the name written by copy and move, when it is not the one read.
	ToHeader string `json:"toHeader,omitempty"`

	// Value is the value written by set, or the case applied by case: lower or upper.
	Value string `json:"value,omitempty"`
	// Pattern is the regular expression that replace looks for in the values.
	Pattern string `json:"pattern,omitempty"`
	// Replacement can use the groups of Pattern, such as $1 or ${1}. Empty removes the match.
	Replacement string `json:"replacement,omitempty"`

	// Append keeps the values that the written header already has.
	Append bool `json:"append,omitempty"`
	// Separator makes Append join every value into one.
	Separator string `json:"separator,omitempty"`

	// Unknown receives the fields that do not exist, which Traefik would otherwise ignore.
	Unknown map[string]interface{} `json:"-" mapstructure:",remain"`
}

// configuredFields returns the names of the fields that have a value, in a fixed order.
func (r Rule) configuredFields() []string {
	fields := []struct {
		name       string
		configured bool
	}{
		{"target", r.Target != ""},
		{"from", r.From != ""},
		{"to", r.To != ""},
		{"header", r.Header != ""},
		{"headerRegex", r.HeaderRegex != ""},
		{"toHeader", r.ToHeader != ""},
		{"value", r.Value != ""},
		{"pattern", r.Pattern != ""},
		{"replacement", r.Replacement != ""},
		{"append", r.Append},
		{"separator", r.Separator != ""},
	}

	var names []string
	for _, field := range fields {
		if field.configured {
			names = append(names, field.name)
		}
	}
	return names
}
