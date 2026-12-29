# Security

1. [judgement] Secrets in logs — `pkg/rules/list.go:58` — CWE-532 · A09:2025; on a 103 the `replace` rule is skipped but the later `move` to the request runs, so a value that the rules redact before logging reaches the access log unredacted; it needs a backend that sends that header in the 103, and the README does not warn about it
   Fix: On 1xx, take the header out of the response without writing it to the request, or document that moved 1xx values skip `replace` and `case`
   Status: done
   Argument: Every rule runs on 1xx responses, on copies, and nothing is logged from them.
