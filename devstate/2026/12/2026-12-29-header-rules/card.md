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

## Merge readiness
Ready for review. 0 items remain.

Priority: P2 — operators need two plugins and must know their hidden rules to change headers safely
Reviewed head: a031208
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/52564233311 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-29-header-rules pushed | `git` |
| OpenSpec | add-header-rules | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-swapheaders/pull/9 | pr-host |
| CI | build 52564233311 succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/52564233311 | https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/52564233311 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_middleware_headers_rules](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/openspec/changes/archive/2026-12-29-add-header-rules/proposal.md) — added

Completed:
- [core_middleware_headers_rules](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/openspec/specs/core_middleware_headers_rules/spec.md) — added


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-29-header-rules on branch 2026-12-29-header-rules targeting main; PR https://github.com/david-garcia-garcia/traefik-swapheaders/pull/9; CI build 52564233311 succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/52564233311.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_standards.md) — 7 total, 0 pending, 7 completed
[Nitpicks](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_nitpicks.md) — 1 total, 0 pending, 1 completed
[Spec](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_spec.md) — 2 total, 0 pending, 2 completed
[Scope](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_scope.md) — 1 total, 0 pending, 1 completed
[Security](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_security.md) — 1 total, 0 pending, 1 completed
[Performance](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/devstate/2026/12/2026-12-29-header-rules/codereview_coverage.md) — 7 total, 0 pending, 7 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 2 added / 0 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | a03120887868701d4c1cc78297f0d0e19932116f | Card must match the branch you measured |

### Stored data model
None.
