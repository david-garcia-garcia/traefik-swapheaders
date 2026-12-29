package rules

import (
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// matcher selects headers by name or by regular expression.
type matcher struct {
	name  string // canonical, empty when regex is used
	regex *regexp.Regexp
}

// newMatcher returns the matcher for the header fields of a rule.
func newMatcher(rule Rule) (matcher, error) {
	if (rule.Header == "") == (rule.HeaderRegex == "") {
		return matcher{}, fmt.Errorf("needs either header or headerRegex")
	}
	if rule.Header != "" {
		name, err := headerName(fieldHeader, rule.Header)
		return matcher{name: name}, err
	}

	regex, err := regexp.Compile("(?i)" + rule.HeaderRegex)
	if err != nil {
		return matcher{}, fmt.Errorf("invalid headerRegex %q: %w", rule.HeaderRegex, err)
	}
	return matcher{regex: regex}, nil
}

// selects reports whether a header with this canonical name is selected.
func (m matcher) selects(name string) bool {
	if m.regex == nil {
		return name == m.name
	}
	return name != HostHeader && m.regex.MatchString(name)
}

// names returns the selected headers that exist, sorted so that the result is always the same.
func (m matcher) names(headers *Headers) []string {
	if m.regex == nil {
		if len(headers.values[m.name]) == 0 {
			return nil
		}
		return []string{m.name}
	}

	var names []string
	for name := range headers.values {
		if m.selects(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// headerName checks a configured header name and returns its canonical form.
func headerName(field, name string) (string, error) {
	for _, char := range name {
		isLetterOrDigit := char >= '0' && char <= '9' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
		if !isLetterOrDigit && !strings.ContainsRune("!#$%&'*+-.^_`|~", char) {
			return "", fmt.Errorf("%s %q is not a valid header name", field, name)
		}
	}
	return http.CanonicalHeaderKey(name), nil
}
