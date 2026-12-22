# Explore

## Concepts
- Unit touched: the root package test file, `plugin_test.go`. Job: tests of `New`, `Plugin.ServeHTTP` and the response header interceptor.
- Seam: Go selects test files by the `_test.go` suffix, so a file name prefix does not change which tests run.
- Call sites: 0 references to `plugin_test.go` by name in tracked files outside `devstate/` (root searched: repository root).
- Reproduce: rename tried in a throwaway copy. `go test -list .` returns the same 5 tests before and after; `go test -v .` reports 20 passes before and after.
- Outside facts used: none beyond the local Go run.

## Decisions
- Chosen: `git mv plugin_test.go zzz_plugin_test.go`, content untouched, so history follows the file.
- Rejected: `zzz_plugin.go` or any name without the `_test.go` suffix. Go would compile it into the plugin and stop running its tests.
- Rejected: renaming the Pester file `scripts/integration-tests.Tests.ps1`. It is not a Go test.
- no live contract

## Open questions
- Q: Does `zzz_` replace the file name or go in front of it?
  Rank: additive asked — no caller refers to the file by name; `requirement.md` Desired asks for a prefix
  Decision: resolved — it goes in front of the current name; the `_test.go` suffix stays.
  By: explore
