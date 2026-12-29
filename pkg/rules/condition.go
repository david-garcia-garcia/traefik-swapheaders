package rules

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

// fromStatus makes a condition read the status code of the response, which is not a header.
const fromStatus = "status"

// Condition is something that has to be true for a rule to run.
type Condition struct {
	// From is what the condition reads: a header set, or status.
	From string `json:"from,omitempty"`
	// Header is the name of the header, when From is a header set.
	Header string `json:"header,omitempty"`
	// Pattern has to match one of the values. Without it, the header only has to exist.
	Pattern string `json:"pattern,omitempty"`
	// Not makes the condition true when it would be false.
	Not bool `json:"not,omitempty"`

	// Unknown receives the fields that do not exist, which Traefik would otherwise ignore.
	Unknown map[string]interface{} `json:"-" mapstructure:",remain"`
}

// compiledCondition is a validated condition.
type compiledCondition struct {
	from    string
	header  string         // canonical, empty when from is not a header set
	pattern *regexp.Regexp // nil when the header only has to exist
	not     bool
}

// compileConditions validates the conditions of a rule.
func compileConditions(phase Phase, configured []Condition) ([]compiledCondition, error) {
	var conditions []compiledCondition
	for index, condition := range configured {
		compiled, err := compileCondition(phase, condition)
		if err != nil {
			return nil, fmt.Errorf("when[%d]: %w", index, err)
		}
		conditions = append(conditions, compiled)
	}
	return conditions, nil
}

// compileCondition validates one condition.
func compileCondition(phase Phase, condition Condition) (compiledCondition, error) {
	compiled := compiledCondition{from: condition.From, not: condition.Not}
	if len(condition.Unknown) > 0 {
		return compiled, fmt.Errorf("unknown fields: %s", UnknownNames(condition.Unknown))
	}

	var err error
	if condition.From == fromStatus {
		err = checkStatusCondition(phase, condition)
	} else {
		compiled.header, err = conditionHeader(phase, condition)
	}
	if err != nil {
		return compiled, err
	}

	if condition.Pattern != "" {
		if compiled.pattern, err = regexp.Compile(condition.Pattern); err != nil {
			return compiled, fmt.Errorf("invalid pattern %q: %w", condition.Pattern, err)
		}
	}
	return compiled, nil
}

// checkStatusCondition checks the fields of a condition on the status code.
func checkStatusCondition(phase Phase, condition Condition) error {
	switch {
	case phase == OnRequest:
		return errNoResponseYet
	case condition.Header != "":
		return errors.New("status does not use header")
	case condition.Pattern == "":
		return errors.New("status needs pattern")
	}
	return nil
}

// conditionHeader checks the fields of a condition on a header and returns its canonical name.
func conditionHeader(phase Phase, condition Condition) (string, error) {
	if condition.From == "" {
		return "", errors.New("needs from")
	}
	if !isHeaderSet(condition.From) {
		return "", fmt.Errorf("unknown from %q: use %s, %s, %s or %s", condition.From, SetRequest, SetResponse, SetOriginalRequest, fromStatus)
	}
	if err := checkHeaderSet(phase, condition.From); err != nil {
		return "", err
	}
	if condition.Header == "" {
		return "", errors.New("needs header")
	}

	name, err := headerName(fieldHeader, condition.Header)
	if err == nil && name == HostHeader && condition.From == SetResponse {
		err = errResponseHost
	}
	return name, err
}

// holds reports whether the condition is true at this moment.
func (c compiledCondition) holds(sets HeaderSets) bool {
	return c.matches(sets) != c.not
}

// matches reports whether any of the values that the condition reads is the expected one.
func (c compiledCondition) matches(sets HeaderSets) bool {
	values := []string{strconv.Itoa(sets.Status)}
	if c.from != fromStatus {
		values = sets.byName(c.from).values[c.header]
	}

	for _, value := range values {
		if c.pattern == nil || c.pattern.MatchString(value) {
			return true
		}
	}
	return false
}
