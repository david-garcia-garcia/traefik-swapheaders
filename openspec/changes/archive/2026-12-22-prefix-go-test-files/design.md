# Design

## Context

See `proposal.md` for motivation. Go treats a file as a test only when its name ends in `_test.go`.

## Goals / Non-Goals

**Goals:**
- Keep the same tests running after the rename.
- Keep the file history traceable.

**Non-Goals:**
- Enforcing the prefix on future test files.

## Decisions

- Put `zzz_` in front of the current name and keep the `_test.go` suffix. Without the suffix, Go would compile the file into the plugin and stop running its tests.
- Use `git mv` with no content edit, so Git records a pure rename.

## Risks / Trade-offs

- [New test files may be added without the prefix] → Not enforced by this change; reviewers have to check it.
