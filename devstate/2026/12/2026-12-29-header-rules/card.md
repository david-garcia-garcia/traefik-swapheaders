## Motivation
Not yet.

## Implementation
Not yet.

## What this changes
**Operators.** None.

**Admin users.** None.

**Developers.** None.

**End users.** None.

## Merge readiness
In progress. 0 items remain.

Priority: unknown — motivation not written
Reviewed head: 132e782
Owner decision: Required. See Explore Decisions.

## Review scores
| Measure | Result | What it means |
| --- | --- | --- |
| Overall readiness | 1/6 | Not ready |
| CI proof | 1/6 | not seen |
| Local tests proof | N/A | remote PR — CI proof covers this |
| Review resolution | 6/6 | no open PR comments |

## Verification
| Check | Result | Evidence |
| --- | --- | --- |
| Branch | 2026-12-29-header-rules pushed | `git` |
| OpenSpec | add-header-rules | `openspec/` |
| Pull request | https://github.com/david-garcia-garcia/traefik-swapheaders/pull/9 | pr-host |
| CI | not seen | caller omitted CI snapshot |
| Local tests | none | handoff.yaml localTests |
| PR comments | no comments | devstate/comments.md |

## Specs
Worktree:
- [core_middleware_headers_rules](https://github.com/david-garcia-garcia/traefik-swapheaders/blob/2026-12-29-header-rules/openspec/changes/add-header-rules/proposal.md) — added


## Deviations from the ask
None.

## Follow-up issues
None.

## How this fits together
Ticket 2026-12-29-header-rules on branch 2026-12-29-header-rules targeting main; PR https://github.com/david-garcia-garcia/traefik-swapheaders/pull/9; CI not seen.

## Explore Decisions
| Question | Rank | Decision | By |
| --- | --- | --- | --- |
| What happens with an unknown key next to `onRequest`, outside the rules? | additive asked — new check; requirement "Unknown actions, missing fields and fields that do not belong to the action fail" | assumed — log a warning instead of failing, because existing configurations may still hold removed options such as the old debug mode. Unknown keys inside a rule do fail. | explore |


## Findings
None.

## Axis review
None.

## Agent review details

### Review metrics
| Metric | Value | Why it matters |
| --- | --- | --- |
| Specs in this PR | 1 added / 0 modified | Same list as ## Specs |
| Open reviewer comments walked | 0 FIX / 0 ANSWER / 0 open | Unanswered review is merge risk |
| Reviewed head | 132e7829487f6c6040d9d1f18035f55102e028f2 | Card must match the branch you measured |

### Stored data model
None.
