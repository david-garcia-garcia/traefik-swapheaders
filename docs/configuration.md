[Documentation](README.md) › Configuration reference

# Configuration reference

Every option of the middleware. Names that do not exist are an error, so a misspelled one cannot go unnoticed.

## Options

| Option | Default | What it does |
| --- | --- | --- |
| `onRequest` | none | Rules that run before the service is called |
| `onResponse` | none | Rules that run before the response is sent to the client |
| `logLevel` | `info` | `debug`, `info`, `warn` or `error`. `debug` logs [each rule that runs](examples-setup.md#see-what-the-rules-do) |
| `logFormat` | `text` | `text` or `json` |

## Actions

| `action` | What it does | Needs | Optional |
| --- | --- | --- | --- |
| `set` | Writes a value | `target`, `header`, `value` | `append`, `separator`, `onlyIfMissing` |
| `delete` | Deletes headers | `target`, `header` or `headerRegex` | |
| `replace` | Replaces every match of a regular expression in the values | `target`, `header` or `headerRegex`, `pattern` | `replacement` |
| `case` | Changes the case of the values | `target`, `header` or `headerRegex`, `value` | |
| `copy` | Writes headers somewhere else | `from`, `to`, `header` or `headerRegex` | `toHeader`, `append`, `separator`, `onlyIfMissing` |
| `move` | The same, and deletes the ones it read | `from`, `to`, `header` or `headerRegex` | `toHeader`, `append`, `separator`, `onlyIfMissing` |

Every action also accepts [`when`](#conditions). A rule does nothing when the header it reads does not exist.

## Fields of a rule

| Field | What it is |
| --- | --- |
| `target` | The headers that the rule changes: `request` or `response` |
| `from` | The headers it reads: `request`, `response` or `originalRequest` |
| `to` | The headers it writes: `request` or `response` |
| `header` | The name of a header, in any case |
| `headerRegex` | A regular expression for the names, in any case |
| `toHeader` | The name to write. Without it, the name does not change |
| `value` | The value that `set` writes, exactly as it is, or `lower` or `upper` for `case` |
| `pattern` | A regular expression for the values |
| `replacement` | What replaces each match. Without it, the match is removed |
| `append` | `true` keeps the existing values and adds another one |
| `separator` | With `append: true`, joins everything into one value |
| `onlyIfMissing` | `true` leaves alone a header that already exists |
| `when` | The [conditions](#conditions) of the rule |

[How it works](how-it-works.md#which-headers-it-uses) says what `request`, `response` and `originalRequest` are.

### What each phase accepts

| | `onRequest` | `onResponse` |
| --- | --- | --- |
| `target` | `request` | `request`, `response` |
| `from` in `copy` | `request`, `originalRequest` | `request`, `response`, `originalRequest` |
| `from` in `move` | `request` | `request`, `response` |
| `to` | `request` | `request`, `response` |

There is a tested [example](examples.md) of every combination.

### Regular expressions

They use the [Go syntax](https://pkg.go.dev/regexp/syntax), which has no lookahead or lookbehind.

- `headerRegex` ignores the case and matches any part of the name: `cookie` also matches `Set-Cookie`. Use `^cookie$` for only one.
- `pattern` depends on the case, unless it starts with `(?i)`.
- In `replacement`, `$1` or `${1}` is the first group. Use `${1}` when a letter, a digit or `_` follows. Write `$$` for a dollar sign. A group that `pattern` does not have is an error.
- In Docker Compose labels, write [every `$` twice](examples-setup.md#docker-labels).

### Existing values

`set`, `copy` and `move` overwrite the header they write.

| | Header has `a`, rule writes `b` |
| --- | --- |
| Without `append` | `b` |
| `append: true` | `a` and `b`, as two values |
| `append: true` and `separator: ", "` | `a, b`, as one value |
| `onlyIfMissing: true` | `a` |

With `onlyIfMissing`, a header with an empty value exists. A `move` that cannot write does not delete the header it read.

When `headerRegex` and `toHeader` are used together, `toHeader` gets the values of every match, in the order of the names.

## Conditions

`when` is a list, and the rule only runs when **all** its conditions are true. For *one or the other*, use `|` in `pattern`, or two rules.

```yaml
when:
  - from: status
    pattern: '^5'
  - from: response
    header: Content-Type
    pattern: '^text/html'
```

| Field | What it is |
| --- | --- |
| `from` | What it reads: `request`, `response`, `originalRequest` or `status` |
| `header` | The name of the header. `status` has none, because it is not a header |
| `pattern` | A regular expression that one of the values has to match. Without it, the header only has to exist |
| `not` | `true` for the opposite: no value matches, or the header does not exist |

- `status` is the code as text, such as `404`. Start the pattern with `^`: `5` alone also matches `205`.
- `status` and `response` can only be used in `onResponse`.
- A condition sees what the previous rules did. Use `originalRequest` for the request as it arrived.
- `103 Early Hints` have their own status, and the final response another one.
- In Docker labels, the first condition is `onResponse[0].when[0].from=status`.

There are [examples](examples-response.md#only-in-some-responses) of all of them.

## Errors

Traefik does not load the middleware when a rule is not valid, and its routers answer 404. The error is in the Traefik log and in the dashboard. It starts with the rule: `onRequest[0]` is the first one of `onRequest`.

| Error | What to do |
| --- | --- |
| `unknown options: …` | Correct the name. The options of `v1.0.0-beta.1`, `responseHeaderToRequestRegex` and `removeMatchingRequestHeaders`, are now [two rules](examples-logging.md#log-a-response-header-and-hide-it-from-the-client) |
| `unknown action "remove"` | Use one of the [actions](#actions) |
| `unknown fields: tarjet` | Correct the name of the field |
| `set needs value` | Add the field. An empty value counts as missing |
| `delete does not use value` | Remove the field |
| `needs either header or headerRegex` | Use one, and only one |
| `set needs header, not headerRegex` | `set` cannot know which names to create |
| `invalid headerRegex` or `invalid pattern` | Correct the regular expression |
| `replacement uses $1abc, which is not a group of pattern` | Write `${1}abc` for a group before text, and `$$` for a dollar sign |
| `unknown header set "client"` | Use `request`, `response` or `originalRequest` |
| `the response does not exist yet: use onResponse` | Move the rule to `onResponse` |
| `originalRequest is read-only` | Read it with `copy`, and write to `request` or `response` |
| `needs a different toHeader when from and to are the same` | The rule would write the header onto itself |
| `separator needs append: true` | Add `append: true` |
| `onlyIfMissing cannot be used with append` | Use one of them |
| `unknown case "title": use lower or upper` | Use one of them |
| `header values cannot contain line breaks or null characters` | Remove them |
| `a response has no Host` | `Host` is only in the request |
| `when[0]: …` | The error is in the first condition of the rule |
| `needs from` or `needs header` | Add the field to the condition |
| `unknown from "path"` | Use one of the [values of `from`](#conditions) |
| `status does not use header` | Remove `header` |
| `status needs pattern` | Every response has a status, so say which one |
| `changing the request Host has no effect in onResponse` | Change it in `onRequest` |
| `a request has only one Host: append needs separator` | Add `separator`, or remove `append` |
