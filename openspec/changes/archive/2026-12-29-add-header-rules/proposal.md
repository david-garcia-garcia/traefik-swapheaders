# Proposal

## Why

The plugin can only move response headers to the request. Other header changes need a second plugin, htransformation, whose rules hide the phase they run in, read values from a different side depending on the rule type, and stop working on the final response after a `103 Early Hints`.

## What Changes

- Add `onRequest` and `onResponse`: ordered lists of header rules.
- Each rule names the header set it acts on: `request`, `response` or the read-only `originalRequest`.
- Add the actions `set`, `delete`, `replace`, `case`, `copy` and `move`.
- Reject invalid rules at startup, including misspelled fields, which Traefik ignores.
- Run response rules when the next handler returns without writing a response.
- **BREAKING**: remove `responseHeaderToRequestRegex` and `removeMatchingRequestHeaders`. A `delete` rule and a `move` rule do the same.
- **BREAKING**: reject unknown options, so that a configuration with the removed ones does not start and leak headers.

Out of scope: conditions by path or status code, `101 Switching Protocols` responses, renaming the module.

## Capabilities

### New Capabilities

- `core_middleware_headers_rules`: header rules by phase and header set.

### Modified Capabilities

None.

## Impact

- `plugin.go`, `pkg/interceptor/`, new `pkg/rules/`, `README.md`, `.traefik.yml`, Go tests, and the integration stack and tests.
- Existing configurations must be rewritten as rules.
