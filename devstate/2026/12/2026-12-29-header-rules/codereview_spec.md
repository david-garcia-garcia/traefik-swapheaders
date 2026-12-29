# Spec

1. [wrong] Appended Host is dropped — `pkg/interceptor/interceptor.go:71` — spec.md "Actions" says that with `append: true` a value is added; with `toHeader`/`header: Host`, `append: true` and no `separator`, the rule loads but only the first value is used, so the backend gets the unchanged Host; requirement.md says a combination that cannot work is a configuration error
   Fix: In `checkHost`, reject a rule that writes Host with `append` and no `separator`
   Status: done
   Argument: append on Host without separator is a configuration error.
2. [judgement] Value lost after a 1xx — `pkg/rules/list.go:56` — spec.md "Informational responses" says every `onResponse` rule applies to the final response; `copy` response to request followed by `delete` on the response loses the value when the next handler keeps its headers after a 103, because the delete on the 103 changes the map that the final response reuses; `httputil.ReverseProxy` clears and refills the map, so it is not affected
   Fix: Restore on the final response the headers that the informational pass took out, or document the limit
   Status: done
   Argument: The final response starts from its own headers after a 1xx.
