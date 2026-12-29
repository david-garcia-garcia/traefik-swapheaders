package rules

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
)

// List holds the validated rules of one phase.
type List struct {
	rules  []compiledRule
	logger *slog.Logger
}

// compiledRule is a validated rule. Rules with a target use it as source and destination.
type compiledRule struct {
	label       string // where the rule is configured, such as onRequest[0]
	action      string
	source      string
	destination string
	matcher     matcher
	toHeader    string // canonical, empty to keep the name
	value       string
	pattern     *regexp.Regexp
	replacement string
	append      bool
	separator   string
}

// takesOutOf reports whether the rule removes the headers it selects from the header set.
func (r compiledRule) takesOutOf(headerSet string) bool {
	return r.source == headerSet && (r.action == ActionDelete || r.action == ActionMove)
}

// Empty reports whether there are no rules.
func (l *List) Empty() bool {
	return len(l.rules) == 0
}

// Uses reports whether any rule reads or writes the header set.
func (l *List) Uses(headerSet string) bool {
	for _, rule := range l.rules {
		if rule.source == headerSet || rule.destination == headerSet {
			return true
		}
	}
	return false
}

// Apply runs every rule in order.
func (l *List) Apply(sets HeaderSets) {
	for _, rule := range l.rules {
		l.applyRule(rule, sets)
	}
}

// ApplyInformational runs every rule on the headers of a response that comes before the final
// one, such as 103 Early Hints. It adds no headers to it and changes nothing else: the request
// is a copy, so only the final response is logged. It returns the previous response headers.
func (l *List) ApplyInformational(sets HeaderSets, response http.Header) http.Header {
	before := response.Clone()
	after := response.Clone()
	if sets.Request != nil {
		sets.Request = NewHeaders(sets.Request.values.Clone())
	}
	sets.Response = NewHeaders(after)
	l.Apply(sets)

	for name := range before {
		if values, ok := after[name]; ok {
			response[name] = values
		} else {
			delete(response, name)
		}
	}
	return before
}

// applyRule runs one rule. The values are not logged because they can be sensitive.
func (l *List) applyRule(rule compiledRule, sets HeaderSets) {
	names := rule.apply(sets.byName(rule.source), sets.byName(rule.destination))
	if len(names) > 0 && l.logger.Enabled(context.Background(), slog.LevelDebug) {
		l.logger.Debug("applied rule", "rule", rule.label, "action", rule.action, "headers", names, "path", sets.Path)
	}
}

// apply runs the rule and returns the names of the headers it selected.
func (r compiledRule) apply(source, destination *Headers) []string {
	if r.action == ActionSet {
		r.write(destination, r.matcher.name, []string{r.value})
		return []string{r.matcher.name}
	}

	names := r.matcher.names(source)
	switch r.action {
	case ActionDelete:
		for _, name := range names {
			source.remove(name)
		}
	case ActionReplace, ActionCase:
		for _, name := range names {
			source.set(name, r.convert(source.values[name]))
		}
	case ActionCopy, ActionMove:
		r.transfer(source, destination, names)
	}
	return names
}

// convert returns the values changed by a replace or case rule.
func (r compiledRule) convert(values []string) []string {
	converted := make([]string, 0, len(values))
	for _, value := range values {
		switch {
		case r.action == ActionReplace:
			value = r.pattern.ReplaceAllString(value, r.replacement)
		case r.value == caseLower:
			value = strings.ToLower(value)
		default:
			value = strings.ToUpper(value)
		}
		converted = append(converted, value)
	}
	return converted
}

// transfer copies or moves the named headers.
func (r compiledRule) transfer(source, destination *Headers, names []string) {
	var collected []string
	for _, name := range names {
		values := cloneValues(source.values[name])
		if r.action == ActionMove {
			source.remove(name)
		}
		if r.toHeader == "" {
			r.write(destination, name, values)
			continue
		}
		collected = append(collected, values...)
	}

	// Written once, so that the values of several headers do not overwrite each other
	if len(collected) > 0 {
		r.write(destination, r.toHeader, collected)
	}
}

// write overwrites, adds or joins values, as the rule says.
func (r compiledRule) write(destination *Headers, name string, values []string) {
	switch {
	case !r.append:
		destination.set(name, values)
	case r.separator == "":
		destination.add(name, values)
	default:
		joined := append(cloneValues(destination.values[name]), values...)
		destination.set(name, []string{strings.Join(joined, r.separator)})
	}
}

// ForgeableRules returns the labels of the onResponse rules that write a response header to
// the request when no onRequest rule surely removes the value sent by the client.
// That value would be logged when the response does not have the header.
func ForgeableRules(onRequest, onResponse *List) []string {
	var labels []string
	for _, rule := range onResponse.rules {
		if rule.source == SetResponse && rule.destination == SetRequest && !onRequest.removes(rule) {
			labels = append(labels, rule.label)
		}
	}
	return labels
}

// removes reports whether a rule removes from the request every header that writer can write.
func (l *List) removes(writer compiledRule) bool {
	written := writer.toHeader
	if written == "" {
		written = writer.matcher.name
	}

	for _, rule := range l.rules {
		if !rule.takesOutOf(SetRequest) {
			continue
		}
		if written != "" && rule.matcher.selects(written) {
			return true
		}
		// Two regular expressions can only be compared by their text
		if written == "" && rule.matcher.regex != nil && rule.matcher.regex.String() == writer.matcher.regex.String() {
			return true
		}
	}
	return false
}
