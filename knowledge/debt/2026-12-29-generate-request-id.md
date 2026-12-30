# Generate a request ID (`X-Request-Id`)

IssueKey: 2026-12-29-header-rules
Size: medium
Action: note

## Why this follow up

A rule cannot write a generated value. Two things are not possible without it:

- Return to the client an ID that Traefik created, so that a user can give it when reporting a problem.
- Send an ID in the header that the service already expects, such as `X-Request-Id`, when the client does not send one.

## Why it was not taken

No concrete use case yet.

## Not in scope: `traceparent`

Traefik creates it with its own `tracing` option, and `sampleRate: 0` is enough. The plugin should not write it. Checked with Traefik v3.8.3:

- With tracing on, Traefik replaces the `traceparent` that a plugin writes.
- With tracing off, the parent ID would be the one of a span that nobody recorded.
- `trace_id` of the access log is the one of Traefik, not the one of the header.
- `sampleRate: 0` adds about 8 µs of processor time to a request, in a short measurement. One `set` rule adds about 47 µs with Yaegi v2 and 120 µs with v1.

A rule cannot return the ID of Traefik either: Traefik writes `traceparent` after the middlewares, where no rule sees it.

## Risks

- Accepting the ID of the client lets it repeat or forge IDs in the log.
- With tracing on, the request has two identifiers.

## Context

It does not depend on [`valueFrom`](2026-12-29-value-from-request-data.md). It can be a field of `set`, instead of `value`:

```yaml
- action: set
  target: request
  header: X-Request-Id
  generate: uuid
```

By default it replaces the ID of the client. `onlyIfMissing`, which exists, would keep it. Unknown fields are errors, so adding `generate` is a compatible change.
