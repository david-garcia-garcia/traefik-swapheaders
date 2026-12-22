# Requirement
IssueKey: 2026-12-22-prefix-go-tests-zzz

## Problem
Go test files do not carry the `zzz_` file name prefix the requester wants.

## Current (code)
- The only tracked Go test file is `plugin_test.go`, at the module root.
- `pkg/interceptor` and `pkg/logger` have no test files: `not found`.
- CI runs the tests by package, not by file name: `.github/workflows/ci.yml` (`go test -v ./...`).

## Desired
- Every Go test file name starts with `zzz_`: `plugin_test.go` becomes `zzz_plugin_test.go`.

## Affected
- `plugin_test.go`

## Out of scope
- Test content, package names and test function names.
- `scripts/integration-tests.Tests.ps1`: a Pester file, not a Go test.

## Unknowns
- Whether any file outside Go tooling refers to `plugin_test.go` by name.

## Tensions
- None.
