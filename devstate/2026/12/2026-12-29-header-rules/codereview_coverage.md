# Test coverage

1. [hard] Assertion does not prove the job — `scripts/integration-rules.Tests.ps1:99` — `Should -Be` ignores case for strings, so the `case` test (lines 137-143) and `host-case` (line 237) pass when the `case` action does nothing; only `upper` on a request header is proven, through the case-sensitive replace of the `order` route
   Fix: Use `Should -BeExactly` in `Assert-OnBothSides` (lines 99-101) and in the Host assertion (line 243), and by default for every value comparison in the file
   Status: done
   Argument: The rules suite uses BeExactly.
2. [hard] Assertion does not prove the job — `scripts/integration-rules.Tests.ps1:56` — when curl returns nothing (timeout, refused or reset connection) the status is 0 and the `do ... while` loop never ends, so a broken request hangs the run instead of failing a test
   Fix: Throw when `$LASTEXITCODE` is not 0 or the first line is not an HTTP status line, and set `timeout-minutes` on the integration job
   Status: done
   Argument: A request without a status line throws, and the CI job has a time limit.
3. [judgement] Assertion does not prove the job — `scripts/integration-rules.Tests.ps1:239` — `host-regex` only checks that Host stays, so it also passes when the `.*` delete rule deletes nothing
   Fix: Also assert that the backend does not receive `x-tenant-host` on that route
   Status: done
   Argument: The test checks that the regex deleted another header.
4. [judgement] Edge case untested — `scripts/integration-rules.Tests.ps1:310` — the README says `onResponse` rules do not apply to a `101` response, but the WebSocket test never checks its headers, and no Go test fails when the `StatusSwitchingProtocols` condition in `pkg/interceptor/interceptor.go:118` is removed
   Fix: Assert that `X-Client` is absent from the 101 response, and test or remove the `WriteHeader(101)` condition
   Status: done
   Argument: Checked in Traefik, and with a Go test for a final 101.
5. [judgement] Edge case untested — `pkg/interceptor/interceptor.go:44` — logging the rule changes when the reverse proxy aborts a response is only tested in compiled Go, not in Yaegi inside Traefik
   Fix: Add an echo option that closes the connection in the middle of the body, and assert that the access log has `X-Early` and `X-Late`
   Status: done
   Argument: New integration test with an aborted response.
6. [judgement] Edge case untested — `pkg/rules/compile.go:157` — a lone `\r` and a null character are rejected, but the tests only use `\r\n` and `\n`, and they stay green when either check is removed
   Fix: Add one case with `\r` and one with `\x00` to `TestCompile_RejectsInvalidRules`
   Status: done
   Argument: Two cases added.
7. [judgement] Assertion does not prove the job — `test-service-response-headers/server.py:83` — the echo service writes a body after 204 and 304, which leaves stray bytes on a keep-alive connection; a request that reuses it before Traefik discards it could get a 502, so the status tests carry a small risk of flaking
   Fix: Do not write the body, nor `Content-Length` for 204, when the status is 204 or 304
   Status: done
   Argument: No body is sent with 204 and 304.
