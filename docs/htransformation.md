[Documentation](README.md) › Coming from htransformation

# Coming from htransformation

These rules replace the ones of [htransformation](https://github.com/tomMoulard/htransformation) v0.5, with another configuration.

In htransformation, a rule changes the request unless it has `SetOnResponse: true`. Here, every rule says when it runs and which headers it uses.

| htransformation | Here | Example |
| --- | --- | --- |
| `SetOnResponse: true` | A rule in `onResponse` with `response` headers | [Change what the client receives](examples-response.md) |
| `Set` | `set` | [Add a header](examples-request.md#add-a-header) |
| `Set` that reads another header with `HeaderPrefix` | `copy` with `from: request`, also in `onResponse`, because htransformation always reads the request | [Copy a header](examples-request.md#copy-a-header-to-another-name), [return the request ID](examples-both.md#return-the-request-id) |
| `Del` | `delete` | [Delete a header](examples-request.md#delete-a-header) |
| `Rename` | `move` with `toHeader` | [Rename a header](examples-request.md#rename-a-header) |
| `RewriteValueRule` | `replace` | [Rewrite a value](examples-request.md#rewrite-a-value-with-groups) |
| `Case` | `case` | [Change the case](examples-request.md#change-to-lower-or-upper-case) |
| `Join` | One `set` or `copy` for each value, with `append: true` and `separator` | [Join a value](examples-request.md#join-a-value-to-the-existing-one), [join two headers](examples-request.md#join-two-headers-into-one) |

These details are different:

- Regular expressions for names do not depend on the case, and never match `Host`.
- `copy` and `move` keep every value of a header. htransformation keeps only one.
- Joining creates the header when it does not exist. `Join` does nothing.
- `set` does not accept an empty value.
- In `replacement`, write `${1}abc` where `ValueReplace` has `$1abc`, and `$$5` for the text `$5`. The plugin does not load with the other form.

htransformation has no rule for these:

- [Log a response header](examples-logging.md) without sending it to the client.
- Run a rule only [with some status codes or headers](examples-response.md#only-in-some-responses).
- Write a header [only when it is missing](examples-request.md#add-a-header-only-when-it-is-missing).
- Use the value that a header had [before the rules changed it](examples-both.md#return-a-header-that-the-service-does-not-get).
