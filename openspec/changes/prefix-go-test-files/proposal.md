# Proposal

## Why

The requester wants every Go test file in the repository to carry the `zzz_` file name prefix. The only Go test file, `plugin_test.go`, does not have it.

## What Changes

- Rename `plugin_test.go` to `zzz_plugin_test.go`, content unchanged.

Out of scope: test content, package and test function names, and the Pester file `scripts/integration-tests.Tests.ps1`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. File naming does not change plugin behavior, so this change sets `skip_specs: true`.

## Impact

- `plugin_test.go` only. CI runs `go test -v ./...`, which selects test files by the `_test.go` suffix, so the workflow does not change.
