# Standards

1. [hard] Leave a trail — `README.md:157` — the comparison names htransformation v0.4, but the v0.4.1 tag has neither `Case` nor `HeaderPrefix` on `Set`. Both appear in v0.5.0, which is what the table describes
   Fix: Write v0.5.0 instead of v0.4
   Status: done
   Argument: The comparison names v0.5.
2. [hard] Leave a trail — `README.md:157` — "do everything" is false: htransformation `Set` accepts an empty `Value` and writes an empty header, and `Join` with a value read from another header leaves a missing target alone. Neither can be written here, and the README never says that `set` rejects an empty value
   Fix: Say "almost everything", list both differences, and add to the `set` description that `value` cannot be empty
   Status: done
   Argument: The README lists what is different, the empty value included.
   Quote:
   ```
   These rules do everything that [htransformation](https://github.com/tomMoulard/htransformation) v0.4 does, with another configuration:
   ```
   Note:
   ```
   pkg/rules/compile.go requiredFields: set needs value. Run: "onRequest[0]: set needs value"
   htransformation pkg/handler/set/set.go Validate only checks Header
   ```
3. [hard] Leave a trail — `README.md:162` — the table does not say where a prefixed value is read. With `SetOnResponse: true`, htransformation `Set` reads it from the request and `Join` from the response, but the row above says to use `response` headers, so a migrated `Set` gets `from: response` and copies nothing. `Set` also copies only the first value, and `copy` copies all
   Fix: Say `copy` with `from: request` for `Set`, and `from: response` for `Join` with `SetOnResponse: true`; mention that `copy` keeps every value
   Status: done
   Argument: The table says which header set is read and that every value is kept.
4. [hard] Leave a trail — `README.md:87` — "Only the access log gets the changes" is false: `updateRequestHeaders` writes to the original request, so middlewares before the plugin see them too once the plugin returns, as `requirement.md` says
   Fix: Say that the access log and the middlewares before the plugin get the changes
   Status: done
   Argument: The table names the middlewares before the plugin.
5. [hard] Leave a trail — `pkg/rules/list.go:69` — the debug lines for moved and removed headers logged the request `path`; the line that replaces them does not, so it cannot be tied to a request
   Fix: Pass the request path to the list when it applies its rules, and log it
   Status: done
   Argument: The debug line has the path again.
6. [hard] Leave a trail — `pkg/rules/compile.go:76` — `compileRule` and `checkHeaderSets` have several logical blocks and no line that introduces them, such as why `target` fills both source and destination or which rules need another `toHeader`
   Fix: Add a one-line comment before each block
   Status: done
   Argument: Block comments added.
7. [judgement] Duplicated Code — `pkg/interceptor/interceptor.go:58` — the end of `ServeNext` repeats the final-response steps of `WriteHeader`: mark as written, build the response set, apply the rules
   Fix: Extract one method for the final response and call it from both
   Status: done
   Argument: Both paths call applyResponseRules.
