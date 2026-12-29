# Generate a request ID

IssueKey: 2026-12-29-header-rules
Size: large
Action: note

## Why this follow up

A rule cannot write a generated value. A request ID lets the client, the service and the access log refer to the same request. Other Traefik plugins exist only for this.

## Why it was not taken

It has to fit the [W3C Trace Context](https://www.w3.org/TR/trace-context/) standard first. Questions to answer:

- Is the value a UUID, or a valid `traceparent` with its trace and parent IDs?
- What happens when the client already sends `traceparent` or `tracestate`?
- What does Traefik do with those headers when its own tracing is on? Two sources of IDs would not match.

## Risks

- An ID that is not part of the trace gives two identifiers for the same request.
- Accepting the ID of the client lets it repeat or forge IDs in the log.

## Context

It would be a source of [`valueFrom`](2026-12-29-value-from-request-data.md). With `onlyIfMissing`, which exists, the ID of the client would be kept.
