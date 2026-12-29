# Requirement
IssueKey: 2026-12-29-header-rules

Turn the plugin from a single response-to-request move into a generic header rule engine that covers everything
https://github.com/tomMoulard/htransformation does, without its design flaws. Test coverage must be EXTENSIVE, in Go
tests and above all in integration tests (the most important ones). Deliver as one pull request.

## Model

The phase (when a rule runs) and the header set (what it acts on) are different concepts, and both are explicit.

- `onRequest`: rules run before the next handler is called.
- `onResponse`: rules run before the response headers are sent.
- Header sets: `request`, `response`, `originalRequest`.
  - `originalRequest`: read-only copy of the request headers as they enter the plugin, before any rule. Readable in both phases.
    Needed because in `onResponse` a header may already be gone
    (https://github.com/tomMoulard/htransformation/pull/127#discussion_r5066903324).
  - `request`: the request as left by the rules run so far. Readable and writable in both phases. In `onResponse` a write only
    reaches the access log and earlier middlewares, and a read does not see changes made by later middlewares.
  - `response`: readable and writable in `onResponse` only.
- A combination that cannot work (for example `target: response` in `onRequest`) is a configuration error.

## Actions

| Action | Fields |
|---|---|
| `set` | `target`, `header`, `value`, optional `append`, `separator` |
| `delete` | `target`, `header` or `headerRegex` |
| `replace` | `target`, `header` or `headerRegex`, `pattern`, `replacement` |
| `case` | `target`, `header` or `headerRegex`, `value`: `lower` or `upper` |
| `copy`, `move` | `from`, `to`, `header` or `headerRegex`, optional `toHeader`, `append`, `separator` |

- `target`, `from` and `to` are always required.
- Exactly one of `header` (literal, any case) and `headerRegex` (case-insensitive, not anchored).
- An existing destination is overwritten; `append: true` adds a value; with `separator` it joins into the same value.
- `toHeader` with `headerRegex` collects every matching value in one header.
- `move` with the same `from` and `to` renames.
- `Host` is supported on the request only, and only as the literal `header`/`toHeader`: a regex never selects it.
- A missing source header does nothing.
- Rules run in the written order inside each phase.
- Unknown actions, missing fields and fields that do not belong to the action fail at startup, naming phase and index.

## Informational responses

On 1xx responses rules change and remove headers but add none, and nothing is logged. The final response gets every rule.
(Changed after code review: applying only `delete` and `move` could log a value before its redaction.)

## No compatibility (changed by the owner after the first implementation)

This is a fresh start, not something on top of the previous move. `responseHeaderToRequestRegex` and
`removeMatchingRequestHeaders` are removed. Unknown options fail at startup, so an old configuration cannot start silently
without hiding its headers. Log a warning at startup when a rule copies or moves a response header to the request without a
matching `onRequest` delete, because clients could then forge the logged value.

## Also fix

When the next handler returns without calling Write or WriteHeader, response rules must still run.

## Out of scope

Conditions by path or status code, `101 Switching Protocols` responses (documented limitation), renaming the module.

## Current (code)
- One behavior, response to request move by regex: `plugin.go` (`Config.ResponseHeaderToRequestRegex`), `pkg/interceptor/interceptor.go` (`WriteHeader`).
- Forged request headers are removed before the next handler: `plugin.go` (`removeMatchingRequestHeaders`).
- The next handler gets a cloned header map, and the original is updated after it returns: `pkg/interceptor/interceptor.go` (`ServeNext`, `updateRequestHeaders`).
- Header rules, phases, header sets, `Host` support: `not found`.
- When the next handler returns without Write or WriteHeader, nothing processes the response headers: `pkg/interceptor/interceptor.go` (`ServeNext`).
- Integration tests: `scripts/integration-tests.Tests.ps1`, `docker-compose.yml`, `scripts/mirroring.yml`, `test-service-response-headers/server.py`.

## Affected
- `plugin.go`, `pkg/interceptor/`, new rule package, `README.md`, `.traefik.yml`, Go tests, integration stack and tests, `.github/workflows/ci.yml` if the stack start changes.

## Unknowns
- Whether Traefik decodes a list of structs into a Yaegi plugin config, from labels and from the file provider.
- Whether Traefik reports misspelled rule fields.
- Whether a changed request `Host` reaches the backend.

## Tensions
- None.
