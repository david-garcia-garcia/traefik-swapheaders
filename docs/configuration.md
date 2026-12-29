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
| `set` | Writes a value | `target`, `header`, `value` | `append`, `separator` |
| `delete` | Deletes headers | `target`, `header` or `headerRegex` | |
| `replace` | Replaces every match of a regular expression in the values | `target`, `header` or `headerRegex`, `pattern` | `replacement` |
| `case` | Changes the case of the values | `target`, `header` or `headerRegex`, `value` | |
| `copy` | Writes headers somewhere else | `from`, `to`, `header` or `headerRegex` | `toHeader`, `append`, `separator` |
| `move` | The same, and deletes the ones it read | `from`, `to`, `header` or `headerRegex` | `toHeader`, `append`, `separator` |

A rule does nothing when the header it reads does not exist.

## Fields of a rule

| Field | What it is |
| --- | --- |
| `target` | The headers that the rule changes: `request` or `response` |
| `from` | The headers it reads: `request`, `response` or `originalRequest` |
| `to` | The headers it writes: `request` or `response` |
| `header` | The name of a header, in any case |
| `headerRegex` | A regular expression for the names, in any case |
| `toHeader` | The name to write. Without it, the name does not change |
| `value` | The value that `set` writes, or `lower` or `upper` for `case` |
| `pattern` | A regular expression for the values |
| `replacement` | What replaces each match. Without it, the match is removed |
| `append` | `true` keeps the existing values and adds another one |
| `separator` | With `append: true`, joins everything into one value |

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
- In `replacement`, `$1` or `${1}` is the first group. Use `${1}` when a letter, a digit or `_` follows. Write `$$` for a dollar sign.
- In Docker Compose labels, write [every `$` twice](examples-setup.md#docker-labels).

### Existing values

`set`, `copy` and `move` overwrite the header they write.

| | Header has `a`, rule writes `b` |
| --- | --- |
| Without `append` | `b` |
| `append: true` | `a` and `b`, as two values |
| `append: true` and `separator: ", "` | `a, b`, as one value |

When `headerRegex` and `toHeader` are used together, `toHeader` gets the values of every match, in the order of the names.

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
| `unknown header set "client"` | Use `request`, `response` or `originalRequest` |
| `the response does not exist yet: use onResponse` | Move the rule to `onResponse` |
| `originalRequest is read-only` | Read it with `copy`, and write to `request` or `response` |
| `needs a different toHeader when from and to are the same` | The rule would write the header onto itself |
| `separator needs append: true` | Add `append: true` |
| `unknown case "title": use lower or upper` | Use one of them |
| `header values cannot contain line breaks or null characters` | Remove them |
| `a response has no Host` | `Host` is only in the request |
| `changing the request Host has no effect in onResponse` | Change it in `onRequest` |
| `a request has only one Host: append needs separator` | Add `separator`, or remove `append` |
