# Nitpicks

1. [hard] Linear coding — `pkg/rules/list.go:58` — `ApplyInformational` and `removes` (line 169) each spell out the same decision, that a rule takes headers out of a set, as `delete` or `move` plus a check of the source
   Fix: Add `func (r compiledRule) takesOutOf(headerSet string) bool` and use it in both
   Status: done
   Argument: The first use was removed, and the other one is the predicate takesOutOf.
