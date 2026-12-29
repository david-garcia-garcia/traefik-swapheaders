# Write request data that is not a header (`valueFrom`)

IssueKey: 2026-12-29-header-rules
Size: large
Action: note

## Why this follow up

`set` only writes a fixed `value`. A rule cannot write the method, the path or the query of the request, which are not headers.

## Why it was not taken

No concrete use case yet: the service already gets the method and the path, and Traefik sends `X-Real-Ip`.

## Risks

- The query can have tokens, which would end in the access log.
- `path` can be the original one or the one rewritten by an earlier middleware.

## Context

It can be added after the first release without breaking a configuration, because the first release guarantees that:

- `value` is always literal. Nothing inside it, such as `${path}` or `{uuid}`, has a meaning.
- Unknown fields are errors, so no working configuration can have a `valueFrom` with another meaning.
- `set` needs `value`. It would need either `value` or `valueFrom`, which only accepts more.

`TestCompile_ValueIsLiteral` and the `value-from` invalid rule of the integration tests protect the first two.

Make `valueFrom` an object with the shape of a `when` condition, not a text. A text could not get parameters later without a second field for each source:

```yaml
valueFrom:
  from: path          # later: method, query, uuid…
  pattern: '^/([^/]+)'  # possible later addition
```

A new source should also work as `from` in `when`, whose unknown values are errors too.
