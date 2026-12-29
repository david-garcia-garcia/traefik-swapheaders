# Run a rule depending on the address of the connection

IssueKey: 2026-12-29-header-rules
Size: large
Action: note

## Why this follow up

Headers such as `CF-Connecting-IP` can only be trusted when the request comes from the CDN. A rule cannot delete them for other addresses.

## Why it was not taken

Traefik should be able to do it with two routers and its `ClientIP` matcher, at the cost of repeating the configuration. This was not tested.

## Risks

- The ranges have to be kept up to date. With an old list, valid headers are deleted.
- Behind another proxy, the address of the connection is the one of that proxy.

## Context

It fits in `when` as another source, which is a compatible change: `from: remoteAddress`. Ranges are not regular expressions, so it needs a field of its own instead of `pattern`, such as `ranges`.
