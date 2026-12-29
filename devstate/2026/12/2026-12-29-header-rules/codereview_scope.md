# Scope

1. [judgement] Scope vs Requirements — `pkg/rules/compile.go:191` — `requirement.md` asks that a combination that cannot work is a configuration error, and that `append: true` adds a value. A rule that writes `Host` with `append: true` and no `separator` is accepted and does nothing when there is already a host, because `interceptor.go:71` keeps only the first value
   Fix: Reject `append` without `separator` in `checkHost` when the rule writes `Host`, and say so in the README
   Status: done
   Argument: append on Host without separator is a configuration error.
   Note:
   ```
   Run: set request Host new.example append:true, request to old.example -> next handler got Host old.example, no error
   ```
