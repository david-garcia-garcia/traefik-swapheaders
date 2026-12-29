# Design

## Context

See `proposal.md` for motivation and `devstate/2026/12/2026-12-29-header-rules/explore.md` for the measurements in Traefik.

## Goals / Non-Goals

**Goals:**
- The configuration alone tells when a rule runs and which headers it reads and writes.
- Everything htransformation does can be expressed.

**Non-Goals:**
- Reading htransformation configurations, or the ones of the first versions of this plugin.
- Conditions, and `101` responses.

## Decisions

- **`pkg/rules` compiles, the interceptor schedules.** Rules only see header sets, so they are tested without HTTP.
- **Rules work on copies.** The next handler gets its own map and the access log's map is updated after it returns. A shared map crashes Traefik when a mirroring service reads it.
- **Request writes in `onResponse` are recorded.** An overwrite replaces the logged value. An append adds to whatever later middlewares left there.
- **`Host` is an entry of the request set while rules run.** Regexes never select it, so a broad pattern cannot change routing to the backend.
- **1xx responses run every rule on copies.** Running only the rules that hide headers skipped a redaction that a later rule depended on, and logged the original value. Headers are not added, nothing is logged, and the final response starts from its own headers.
- **Unknown options and rule fields are collected with a `remain` field and rejected.** Traefik drops them silently, and an ignored option can leave headers unhidden.
- **Copies are made only when a rule needs them.** `originalRequest` costs nothing when unused.

## Risks / Trade-offs

- [A client can forge a logged value when nobody deletes it in `onRequest`] → warning at startup and README recipe.
- [`onResponse` does not see request headers added by later middlewares] → documented with the middleware order.
