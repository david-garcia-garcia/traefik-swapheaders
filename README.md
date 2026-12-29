# 🔄 Traefik SwapHeaders Plugin

[![Build Status](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml/badge.svg)](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/david-garcia-garcia/traefik-swapheaders)](https://goreportcard.com/report/github.com/david-garcia-garcia/traefik-swapheaders)
[![License](https://img.shields.io/badge/license-Apache%202.0-brightgreen.svg)](LICENSE)

A Traefik plugin that changes request and response headers with ordered rules: set, delete, replace, copy, move or change their case. Rules can also move headers between the response and the request, so that applications add data to the Traefik access logs without sending it to end clients.

## Installation

> ⚠️ **IMPORTANT REQUIREMENTS**
>
> - **Traefik v3.8.3** is the version the plugin is tested with, and the recommended one.
> - Versions before v2.11.1 cannot load the plugin because they lack the Go `log/slog` package.

### Traefik Plugin Registry Installation

Add to your Traefik static configuration:

```yaml
experimental:
  plugins:
    swapheaders:
      moduleName: github.com/david-garcia-garcia/traefik-swapheaders
      version: v1.0.0-beta.1
```

### Local Plugin Installation

Create or modify your Traefik static configuration:

```yaml
experimental:
  localPlugins:
    swapheaders:
      moduleName: github.com/david-garcia-garcia/traefik-swapheaders
```

## Configuration

The plugin has two lists of rules, `onRequest` and `onResponse`, and the logging options:

| Option | Description |
|---|---|
| `onRequest` | Rules that run before the service is called |
| `onResponse` | Rules that run before the response is sent to the client |
| `logLevel` | `debug`, `info` (default), `warn` or `error`. `debug` logs each applied rule and the names of its headers |
| `logFormat` | `text` (default) or `json` |

### Header Rules

A rule says **when** it runs and **which headers** it uses, which are two different things:

- The list is the moment. `onRequest` rules run before the service is called, and `onResponse` rules before the response is sent to the client. Each list runs in the written order.
- `target`, `from` and `to` are the headers.

| Headers | What they are | `onRequest` | `onResponse` |
|---|---|---|---|
| `request` | The request, with the changes of the rules that already ran | Read and write. The service and the access log get the changes | Read and write. The access log and the middlewares before the plugin get the changes, but not the service, which already has the request |
| `response` | The response, with the changes of the rules that already ran | Not available | Read and write. The client gets the changes |
| `originalRequest` | The request as it reached the plugin, before any rule | Read | Read |

```yaml
http:
  middlewares:
    my-headers:
      plugin:
        swapheaders:
          onRequest:
            - action: delete          # the service does not get the ID of the client
              target: request
              header: X-Request-Id
            - action: set
              target: request
              header: X-Environment
              value: production
          onResponse:
            - action: copy            # but the client gets it back
              from: originalRequest
              to: response
              header: X-Request-Id
            - action: delete
              target: response
              header: Server
```

| Action | What it does | Fields |
|---|---|---|
| `set` | Writes a value | `target`, `header`, `value` |
| `delete` | Deletes headers | `target` |
| `replace` | Replaces every match of a regular expression in the values | `target`, `pattern`, `replacement` (empty removes the match) |
| `case` | Changes the case of the values | `target`, `value`: `lower` or `upper` |
| `copy` | Writes headers somewhere else | `from`, `to`, optional `toHeader` |
| `move` | The same, and deletes the ones it read | `from`, `to`, optional `toHeader` |

**Choosing headers.** Every rule needs either `header`, a name, or `headerRegex`, a regular expression for the names. `set` only accepts `header`. Neither depends on the case. `headerRegex` is not anchored: `cookie` also matches `Set-Cookie`, so use `^cookie$` for only one.

**Existing values.** `set`, `copy` and `move` overwrite the header they write. With `append: true` they add another value, and with `append: true` and `separator: ", "` they join everything into one value.

**Renaming and collecting.** `move` with the same `from` and `to` renames a header to `toHeader`. With `headerRegex`, `toHeader` gets the values of every matching header, in name order.

**Host.** `header: Host` and `toHeader: Host` use the host of the request. `headerRegex` never matches it, so a broad pattern cannot change it by accident. It can only be changed in `onRequest`, and it has a single value: `append` needs `separator`, and only the first of several values is used. The host in the access log does not change, because Traefik reads it before. Without a host, Traefik sends the address of the service.

**Replacement.** `$1` or `${1}` is the first group of `pattern`. Use `${1}` when a letter, a digit or `_` follows. `pattern` depends on the case unless it starts with `(?i)`. In Docker Compose labels, write `$$` for each `$`.

**Missing headers.** A rule does nothing when the header it reads does not exist.

**Errors.** Traefik does not load the middleware when a rule is not valid or an option does not exist, and that includes misspelled names. The error names the rule, such as `onRequest[0]: unknown fields: tarjet`.

With Docker labels, the number in brackets is the position of the rule:

```yaml
labels:
  - "traefik.http.middlewares.my-headers.plugin.swapheaders.onResponse[0].action=delete"
  - "traefik.http.middlewares.my-headers.plugin.swapheaders.onResponse[0].target=response"
  - "traefik.http.middlewares.my-headers.plugin.swapheaders.onResponse[0].header=Server"
```

#### Order of the Middlewares

Middlewares get the request in the order of the router's list, and the response in the opposite order. The plugin only sees what reaches it:

- `originalRequest` has the changes of the middlewares before the plugin. It is not always what the client sent.
- `onResponse` rules do not see the request headers added by middlewares after the plugin, such as a `forwardAuth`. Put the plugin after them to use those headers.
- Response headers added by middlewares before the plugin cannot be changed. Put the plugin before them in the list to change those headers.

#### Coming from htransformation

These rules replace the ones of [htransformation](https://github.com/tomMoulard/htransformation) v0.5, with another configuration:

| htransformation | Here |
|---|---|
| `SetOnResponse: true` | A rule in `onResponse` with `response` headers |
| `Set` | `set` |
| `Set` that reads another header with `HeaderPrefix` | `copy` with `from: request`, also in `onResponse`, because htransformation always reads the request |
| `Del` | `delete` |
| `Rename` | `move` with `toHeader` |
| `RewriteValueRule` | `replace` |
| `Case` | `case` |
| `Join` | One `set` or `copy` for each value, with `append: true` and `separator` |

These details are different:

- Regular expressions for names do not depend on the case, and never match `Host`.
- `copy` and `move` keep every value of a header. htransformation keeps only one.
- Joining creates the header when it does not exist. `Join` does nothing.
- `set` does not accept an empty value.

## Logging Response Headers

Applications can add data to the Traefik access logs, such as the user or the tenant, in response headers that clients do not get:

```yaml
http:
  middlewares:
    log-app-headers:
      plugin:
        swapheaders:
          onRequest:
            - action: delete          # clients cannot forge the logged values
              target: request
              headerRegex: "^x-(app|metrics)-"
          onResponse:
            - action: move            # logged with the request, and not sent to the client
              from: response
              to: request
              headerRegex: "^x-(app|metrics)-"
```

With this response of the application:

- `X-App-Metrics: request-count:123` appears in the access log as `request_X-App-Metrics`, and the client does not get it.
- `X-Other-Header: value` does not match, so the client gets it and it is not logged with the request.

Traefik does not log headers by default. Keep the ones you need in the static configuration:

```yaml
accessLog:
  filePath: "/var/log/traefik/access.log"
  format: json
  fields:
    headers:
      names:
        X-App-Metrics: keep
        X-Metrics-RequestId: keep
```

The moved headers are added to the request once the response has finished, so the services and middlewares behind the plugin, including [mirrors](https://doc.traefik.io/traefik/routing/services/#mirroring-service), do not receive them.

### Forged Values

The access log records request headers, so a client could send `X-App-Metrics` and have its own value logged as if the application had set it. The `delete` rule prevents it, even when the response does not have the header. The plugin logs a warning at startup when a rule writes a response header to the request and it cannot find that `delete` rule.

- **The application does not receive the deleted headers.** This includes the ones that Traefik or a previous middleware adds: a pattern as broad as `^x-` also deletes `X-Forwarded-For` and `X-Real-Ip`. Use a pattern that only matches your own headers.
- **Only requests that reach the plugin are protected.** Put it first in the middleware chain: if an earlier middleware rejects the request, or no router matches it, the client's headers are logged as sent. Attaching it to the entry point covers every router.

## Known Limitations

- On protocol upgrades such as WebSocket, `onResponse` rules do not apply to the `101 Switching Protocols` response, so its headers **do reach the client**.
- On other informational responses, such as `103 Early Hints`, rules change and remove the headers of that response, but do not add any, and nothing is logged. The final response gets every rule with its own headers.

## Testing

### Unit Tests

```bash
go test -v ./...
```

### Integration Tests

```powershell
.\Test-Integration.ps1
```

Or using Docker Compose:

```bash
docker compose up -d
# Wait for services to be ready
.\Test-Integration.ps1 -SkipWait
```

If ports 8000 and 8080 are in use, set `TEST_HTTP_PORT` and `TEST_API_PORT` to other ones before starting the services.

## Development

### Building

```bash
go build
```

### Running Tests

```bash
# Unit tests
go test ./...

# Integration tests
docker compose up -d
.\Test-Integration.ps1
```

## Releasing

1. Update the version in the installation example of this file and merge it to `main`.
2. Tag that commit and push the tag:

   ```bash
   git tag v1.0.0-beta.1
   git push origin v1.0.0-beta.1
   ```

The release workflow runs the full CI and then publishes the GitHub release. Tags with a suffix (`-alpha.N`, `-beta.N`, `-rc.N`) are published as pre-releases. Do not move or reuse a published tag: Go module proxies keep the first version they see.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
