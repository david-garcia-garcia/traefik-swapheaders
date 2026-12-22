# Tasks

## 1. Rename

- [x] 1.1 Rename `plugin_test.go` to `zzz_plugin_test.go` with `git mv` and verify Git reports a 100% rename
- [x] 1.2 Verify that no tracked Go test file lacks the `zzz_` prefix
- [x] 1.3 Run `go test -v ./...` and verify the same 5 tests pass
