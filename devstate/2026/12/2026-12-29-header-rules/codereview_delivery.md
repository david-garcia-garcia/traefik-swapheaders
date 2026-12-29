# Delivery

## Motivation
The plugin does one thing: it moves the response headers that match a regular expression to the request, so that they appear in the access log and do not reach the client. Any other header change needs a second plugin, usually htransformation.

In htransformation, a rule changes the request unless it says `SetOnResponse: true`, so a `Del` rule for `Server` without that flag silently deletes the wrong header. `Set` reads the value to copy from the request and `Join` reads it from the response. After a `103 Early Hints`, its response rules do not run on the final response, and a header that should be hidden reaches the client. It also has no rule that moves a response header to the request.

A phase alone is not enough to fix this. While the response is processed, a rule may need to change the response or the logged request, and it may need a request header that an earlier rule already deleted, such as an `X-Request-Id` that is hidden from the service and returned to the client.

Priority: P2 — operators need two plugins and must know their hidden rules to change headers safely

## Implementation
Rules are validated and applied in a new package, `pkg/rules`, that only knows header sets: `request`, `response` and a read-only `originalRequest`. The interceptor decides when each list runs and gives the rules copies of the request headers. The header map that the access log reads is updated only after the next handler has returned, because a mirroring service can still be reading it.

What an `onResponse` rule writes to the request is recorded and applied last, so headers changed by later middlewares are kept unless a rule overwrites them. `Host` is one more request header while the rules run, but regular expressions never match it. The rules replace the previous options, which are removed.

On a `103 Early Hints`, the rules run on copies: they hide and redact its headers, but add none and log nothing.

Traefik drops unknown plugin options without notice. The plugin collects them and refuses to load, so a configuration with the removed options cannot start and leak headers.

## What this changes
**Operators.** Breaking: `responseHeaderToRequestRegex` and `removeMatchingRequestHeaders` are gone, and a configuration that has them does not load. The new `onRequest` and `onResponse` lists hold ordered header rules, and the README has the two that do the same.

**Admin users.** None.

**Developers.** The integration stack accepts other ports with `TEST_HTTP_PORT` and `TEST_API_PORT`.

**End users.** None.
