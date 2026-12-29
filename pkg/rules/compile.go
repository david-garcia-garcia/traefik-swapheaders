package rules

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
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
		ActionSet:     {fieldAppend, fieldSeparator},
		ActionReplace: {fieldReplacement},
		ActionCopy:    {fieldToHeader, fieldAppend, fieldSeparator},
		ActionMove:    {fieldToHeader, fieldAppend, fieldSeparator},
	}
)

// Shortcut is a list of rules that comes from another option of the plugin.
type Shortcut struct {
	Option string // name of the option, for logs and errors
	Rules  []Rule
}

// Compile validates the rules of a phase and prepares them to be applied, those of the shortcut first.
func Compile(phase Phase, shortcut Shortcut, configured []Rule, logger *slog.Logger) (*List, error) {
	list := &List{logger: logger}
	for _, rule := range shortcut.Rules {
		if err := list.compileAndAdd(phase, shortcut.Option, rule); err != nil {
			return nil, err
		}
	}
	list.shortcutRules = len(list.rules)

	for index, rule := range configured {
		if err := list.compileAndAdd(phase, fmt.Sprintf("%s[%d]", phase, index), rule); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// compileAndAdd adds one rule to the list. The label says where the rule is configured.
func (l *List) compileAndAdd(phase Phase, label string, rule Rule) error {
	compiled, err := compileRule(phase, rule)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	compiled.label = label
	l.rules = append(l.rules, compiled)
	return nil
}

// compileRule validates one rule.
func compileRule(phase Phase, rule Rule) (compiledRule, error) {
	if err := checkFields(rule); err != nil {
		return compiledRule{}, err
	}

	compiled := compiledRule{
		action:      rule.Action,
		source:      rule.From,
		destination: rule.To,
		value:       rule.Value,
		replacement: rule.Replacement,
		append:      rule.Append,
		separator:   rule.Separator,
	}
	if rule.Target != "" {
		compiled.source, compiled.destination = rule.Target, rule.Target
	}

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

	if err := checkValues(rule); err != nil {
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
		names := make([]string, 0, len(rule.Unknown))
		for name := range rule.Unknown {
			names = append(names, name)
		}
		sort.Strings(names)
		return fmt.Errorf("unknown fields: %s", strings.Join(names, ", "))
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
	for _, text := range []string{rule.Value, rule.Replacement, rule.Separator} {
		if strings.ContainsAny(text, "\r\n\x00") {
			return errors.New("header values cannot contain line breaks or null characters")
		}
	}
	return nil
}

// checkHeaderSets checks that the header sets exist and can be used in the phase.
func checkHeaderSets(phase Phase, rule compiledRule) error {
	for _, name := range []string{rule.source, rule.destination} {
		switch name {
		case SetRequest, SetOriginalRequest:
		case SetResponse:
			if phase == OnRequest {
				return errors.New("the response does not exist yet: use onResponse")
			}
		default:
			return fmt.Errorf("unknown header set %q: use %s, %s or %s", name, SetRequest, SetResponse, SetOriginalRequest)
		}
	}

	writesSource := rule.action == ActionMove
	if rule.destination == SetOriginalRequest || writesSource && rule.source == SetOriginalRequest {
		return fmt.Errorf("%s is read-only", SetOriginalRequest)
	}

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
		return errors.New("a response has no Host")
	}
	if (writesHost || removesHost) && phase == OnResponse {
		return errors.New("changing the request Host has no effect in onResponse")
	}
	return nil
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
