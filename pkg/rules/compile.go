package rules

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Phase is the moment when a list of rules runs, named as in the configuration.
type Phase string

const (
	// OnRequest runs before the next handler is called.
	OnRequest Phase = "onRequest"
	// OnResponse runs before the response headers are sent.
	OnResponse Phase = "onResponse"
)

// Errors that a rule and its conditions share.
var (
	errNoResponseYet = errors.New("the response does not exist yet: use onResponse")
	errResponseHost  = errors.New("a response has no Host")
)

// groupReference finds what Go replaces in a replacement: $$, $name and ${name}.
var groupReference = regexp.MustCompile(`\$(?:\$|\{([\p{L}\p{Nd}_]+)\}|([\p{L}\p{Nd}_]+))`)

// Fields that each action needs and accepts, besides header and headerRegex.
var (
	requiredFields = map[string][]string{
		ActionSet:     {fieldTarget, fieldValue},
		ActionDelete:  {fieldTarget},
		ActionReplace: {fieldTarget, fieldPattern},
		ActionCase:    {fieldTarget, fieldValue},
		ActionCopy:    {fieldFrom, fieldTo},
		ActionMove:    {fieldFrom, fieldTo},
	}
	optionalFields = map[string][]string{
		ActionSet:     {fieldAppend, fieldSeparator, fieldMissing},
		ActionReplace: {fieldReplacement},
		ActionCopy:    {fieldToHeader, fieldAppend, fieldSeparator, fieldMissing},
		ActionMove:    {fieldToHeader, fieldAppend, fieldSeparator, fieldMissing},
	}
)

// Compile validates the rules of a phase and prepares them to be applied.
func Compile(phase Phase, configured []Rule, logger *slog.Logger) (*List, error) {
	list := &List{logger: logger}
	for index, rule := range configured {
		label := fmt.Sprintf("%s[%d]", phase, index)
		compiled, err := compileRule(phase, rule)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		compiled.label = label
		list.rules = append(list.rules, compiled)
	}
	return list, nil
}

// compileRule validates one rule.
func compileRule(phase Phase, rule Rule) (compiledRule, error) {
	if err := checkFields(rule); err != nil {
		return compiledRule{}, err
	}

	// A target is both the set that is read and the one that is written
	compiled := compiledRule{
		action:      rule.Action,
		source:      rule.From,
		destination: rule.To,
		value:       rule.Value,
		replacement: rule.Replacement,
		append:      rule.Append,
		separator:   rule.Separator,

		onlyIfMissing: rule.OnlyIfMissing,
	}
	if rule.Target != "" {
		compiled.source, compiled.destination = rule.Target, rule.Target
	}

	// Names and regular expressions
	var err error
	if compiled.matcher, err = newMatcher(rule); err != nil {
		return compiledRule{}, err
	}
	if compiled.toHeader, err = headerName(fieldToHeader, rule.ToHeader); err != nil {
		return compiledRule{}, err
	}
	if compiled.pattern, err = regexp.Compile(rule.Pattern); err != nil {
		return compiledRule{}, fmt.Errorf("invalid pattern %q: %w", rule.Pattern, err)
	}
	if compiled.conditions, err = compileConditions(phase, rule.When); err != nil {
		return compiledRule{}, err
	}

	// Combinations that are valid field by field, but cannot work
	if err := checkValues(rule); err != nil {
		return compiledRule{}, err
	}
	if err := checkGroups(compiled.pattern, rule.Replacement); err != nil {
		return compiledRule{}, err
	}
	if err := checkHeaderSets(phase, compiled); err != nil {
		return compiledRule{}, err
	}
	return compiled, checkHost(phase, compiled)
}

// checkFields checks that the rule has the fields of its action and no other.
func checkFields(rule Rule) error {
	required, ok := requiredFields[rule.Action]
	if !ok {
		return fmt.Errorf("unknown action %q: use set, delete, replace, case, copy or move", rule.Action)
	}

	if len(rule.Unknown) > 0 {
		return fmt.Errorf("unknown fields: %s", UnknownNames(rule.Unknown))
	}

	configured := rule.configuredFields()
	for _, name := range required {
		if !contains(configured, name) {
			return fmt.Errorf("%s needs %s", rule.Action, name)
		}
	}
	for _, name := range configured {
		isMatcher := name == fieldHeader || name == fieldHeaderRegex
		if !isMatcher && !contains(required, name) && !contains(optionalFields[rule.Action], name) {
			return fmt.Errorf("%s does not use %s", rule.Action, name)
		}
	}
	return nil
}

// checkValues checks the fields whose content depends on the action.
func checkValues(rule Rule) error {
	if rule.Action == ActionSet && rule.HeaderRegex != "" {
		return errors.New("set needs header, not headerRegex")
	}
	if rule.Action == ActionCase && rule.Value != caseLower && rule.Value != caseUpper {
		return fmt.Errorf("unknown case %q: use %s or %s", rule.Value, caseLower, caseUpper)
	}
	if rule.Separator != "" && !rule.Append {
		return errors.New("separator needs append: true")
	}
	if rule.OnlyIfMissing && rule.Append {
		return errors.New("onlyIfMissing cannot be used with append")
	}
	for _, text := range []string{rule.Value, rule.Replacement, rule.Separator} {
		if strings.ContainsAny(text, "\r\n\x00") {
			return errors.New("header values cannot contain line breaks or null characters")
		}
	}
	return nil
}

// checkGroups checks that the replacement only uses groups of the pattern. Go replaces any other
// one with nothing, which would silently remove part of the value: $1abc is a group named 1abc.
func checkGroups(pattern *regexp.Regexp, replacement string) error {
	for _, reference := range groupReference.FindAllStringSubmatch(replacement, -1) {
		name := reference[1] + reference[2]
		if name == "" || contains(pattern.SubexpNames(), name) {
			continue
		}
		number, err := strconv.Atoi(name)
		if err != nil || strconv.Itoa(number) != name || number > pattern.NumSubexp() {
			return fmt.Errorf("replacement uses %s, which is not a group of pattern: write ${1} before a letter, a digit or _, and $$ for a dollar sign", reference[0])
		}
	}
	return nil
}

// checkHeaderSet checks that a header set exists and can be read in the phase.
func checkHeaderSet(phase Phase, name string) error {
	if !isHeaderSet(name) {
		return fmt.Errorf("unknown header set %q: use %s, %s or %s", name, SetRequest, SetResponse, SetOriginalRequest)
	}
	if name == SetResponse && phase == OnRequest {
		return errNoResponseYet
	}
	return nil
}

// checkHeaderSets checks that the header sets exist and can be used in the phase.
func checkHeaderSets(phase Phase, rule compiledRule) error {
	// Both sets must exist in this phase
	for _, name := range []string{rule.source, rule.destination} {
		if err := checkHeaderSet(phase, name); err != nil {
			return err
		}
	}

	// The original request cannot be written
	writesSource := rule.action == ActionMove
	if rule.destination == SetOriginalRequest || writesSource && rule.source == SetOriginalRequest {
		return fmt.Errorf("%s is read-only", SetOriginalRequest)
	}

	// A header cannot be copied or moved onto itself
	isTransfer := rule.action == ActionCopy || rule.action == ActionMove
	if isTransfer && rule.source == rule.destination && (rule.toHeader == "" || rule.toHeader == rule.matcher.name) {
		return errors.New("needs a different toHeader when from and to are the same")
	}
	return nil
}

// checkHost checks that Host is only used where it exists and where changing it has an effect.
func checkHost(phase Phase, rule compiledRule) error {
	readsHost := rule.matcher.name == HostHeader
	writesHost := rule.toHeader == HostHeader || readsHost && rule.toHeader == ""
	removesHost := readsHost && rule.action == ActionMove

	if readsHost && rule.source == SetResponse || writesHost && rule.destination == SetResponse {
		return errResponseHost
	}
	if (writesHost || removesHost) && phase == OnResponse {
		return errors.New("changing the request Host has no effect in onResponse")
	}
	if writesHost && rule.append && rule.separator == "" {
		return errors.New("a request has only one Host: append needs separator")
	}
	return nil
}

// UnknownNames lists the names of the settings that do not exist, for error messages.
func UnknownNames(unknown map[string]interface{}) string {
	names := make([]string, 0, len(unknown))
	for name := range unknown {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// contains reports whether names includes name.
func contains(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}
