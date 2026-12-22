## Motivation
The repository has one Go test file, `plugin_test.go`, which tests plugin creation, header handling in `ServeHTTP` and the response header interceptor.

The requester wants every Go test file name to start with `zzz_`, and this one does not. Leaving it means the naming rule is not met. There is no effect on the plugin at runtime.

Priority: P3 — tests only, no current user or operator harm

## Implementation
The file is renamed to `zzz_plugin_test.go` with no content change, and Git records it as a 100% rename. The `_test.go` suffix stays because Go uses it to recognise test files, so the same 5 tests keep running.

## What this changes
**Operators.** None.

**Admin users.** None.

**Developers.** The root package tests are now in `zzz_plugin_test.go`.

**End users.** None.

## Merge readiness
Ready for review. 0 items remain.

Priority: P3 — tests only, no current user or operator harm
Reviewed head: 89ab644
Owner decision: None.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 6/6 | Ready |
| CI proof | 6/6 | succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/51060800039 |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-22-prefix-go-tests-zzz pushed | `git` |
| OpenSpec | prefix-go-test-files | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-swapheaders/pull/2 | pr-host |
| CI | build 157656307400 succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/51060800039 | https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/51060800039 |
| Local tests | passed | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
None.

## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-22-prefix-go-tests-zzz on branch 2026-12-22-prefix-go-tests-zzz targeting main; PR https://github.com/david-garcia-garcia/traefik-swapheaders/pull/2; CI build 157656307400 succeeded https://github.com/david-garcia-garcia/traefik-swapheaders/actions/runs/51060800039.

## Explore Decisions
None.

## Findings
None.

## Axis review
[Standards](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_standards.md) — 1 total, 0 pending, 0 completed, 1 skipped
[Nitpicks](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_nitpicks.md) — 0 total, 0 pending, 0 completed
[Spec](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_spec.md) — 0 total, 0 pending, 0 completed
[Scope](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_scope.md) — 0 total, 0 pending, 0 completed
[Security](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_security.md) — 0 total, 0 pending, 0 completed
[Performance](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_performance.md) — 0 total, 0 pending, 0 completed
[Dead](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_dead.md) — 0 total, 0 pending, 0 completed
[Test coverage](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-22-prefix-go-tests-zzz/devstate/2026/12/2026-12-22-prefix-go-tests-zzz/codereview_coverage.md) — 0 total, 0 pending, 0 completed


## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | none | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 89ab6448db0a1ae6752f0ca7de85d6ab33d331e1 | Card must match the branch you measured |

### Stored data model
None.
