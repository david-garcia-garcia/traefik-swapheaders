# 🔄 Traefik SwapHeaders Plugin

[![Build Status](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml/badge.svg)](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/david-garcia-garcia/traefik-swapheaders)](https://goreportcard.com/report/github.com/david-garcia-garcia/traefik-swapheaders)
[![License](https://img.shields.io/badge/license-Apache%202.0-brightgreen.svg)](LICENSE)

A Traefik plugin that changes request and response headers with ordered rules. It can also move headers between the response and the request, so that applications add data to the Traefik access logs without sending it to end clients.

- [Header rules](#header-rules): set, delete, replace, copy, move or change the case of headers.
- [Logging response headers](#use-case-logging-response-headers): one option for the most common case.

## Use Case: Logging Response Headers

**Problem**: You want apps to send response headers so they appear in access logs, but you don't want them to be available to end clients.

**Solution**: This middleware intercepts response headers matching a regex pattern and:
1. Moves them to request headers (so they appear in Traefik access logs)
2. Removes them from the response (so they're not sent to clients)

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

### Dynamic Configuration

```yaml
http:
  middlewares:
    swapheaders:
      plugin:
        swapheaders:
          # Regular expression to match response header names to move to request
          # Headers matching this pattern will be moved from response to request
          responseHeaderToRequestRegex: "^x-(app|metrics)-"
          
          # Optional: remove matching headers sent by the client (default: true)
          removeMatchingRequestHeaders: true
          
          # Optional: rules for any other change, described in "Header Rules"
          onRequest: []
          onResponse: []
          
          # Optional: Logging configuration
          logLevel: "info"   # Available: debug, info, warn, error
          logFormat: "text"  # Available: json, text
```

Unknown options are ignored with a warning in the log.

### Header Rules

A rule says **when** it runs and **which headers** it uses, which are two different things:

- The list is the moment. `onRequest` rules run before the service is called, and `onResponse` rules before the response is sent to the client. Each list runs in the written order.
- `target`, `from` and `to` are the headers.

| Headers | What they are | `onRequest` | `onResponse` |
|---|---|---|---|
| `request` | The request, with the changes of the rules that already ran | Read and write. The service and the access log get the changes | Read and write. Only the access log gets the changes, because the service already has the request |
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

**Host.** `header: Host` and `toHeader: Host` use the host of the request. `headerRegex` never matches it, so a broad pattern cannot change it by accident. It can only be changed in `onRequest`. The host in the access log does not change, because Traefik reads it before. Without a host, Traefik sends the address of the service.

**Replacement.** `$1` or `${1}` is the first group of `pattern`. Use `${1}` when a letter, a digit or `_` follows. `pattern` depends on the case unless it starts with `(?i)`. In Docker Compose labels, write `$$` for each `$`.

**Missing headers.** A rule does nothing when the header it reads does not exist.

**Errors.** Traefik does not load the middleware when a rule is not valid, and that includes misspelled fields. The error names the rule, such as `onRequest[0]: unknown fields: tarjet`.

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

These rules do everything that [htransformation](https://github.com/tomMoulard/htransformation) v0.4 does, with another configuration:

| htransformation | Here |
|---|---|
| `SetOnResponse: true` | A rule in `onResponse` with `response` headers |
| `Set` | `set`, or `copy` when `HeaderPrefix` reads another header |
| `Del` | `delete` |
| `Rename` | `move` with `toHeader`. It keeps every value |
| `RewriteValueRule` | `replace` |
| `Case` | `case` |
| `Join` | One `set` or `copy` for each value, with `append: true` and `separator`. It creates the header if it does not exist |

Regular expressions for names do not depend on the case here, and never match `Host`.

### Forged Request Headers

The access log records request headers, so a client could send a header such as `X-App-Metrics` and have its own value logged as if the app had set it. To prevent this, the plugin removes every request header that matches `responseHeaderToRequestRegex` before calling the app, even if the response then has no matching header.

- **The app does not receive those headers.** This includes the ones Traefik or a previous middleware adds: a pattern as broad as `^x-` also removes `X-Forwarded-For` and `X-Real-Ip`. Use a pattern that only matches your own headers.
- **Only requests that reach the plugin are protected.** Put it first in the middleware chain: if an earlier middleware rejects the request, or no router matches it, the client's headers are logged as sent. Attaching it to the entry point covers every router.
- Set `removeMatchingRequestHeaders: false` if the app needs to receive those headers. Their logged values can then be forged.

`responseHeaderToRequestRegex` is the same as the two rules below, which run before the other ones. When you write your own rules, do not forget the first one. The plugin logs a warning at startup when it cannot find it.

```yaml
onRequest:
  - action: delete
    target: request
    headerRegex: "^x-(app|metrics)-"
onResponse:
  - action: move
    from: response
    to: request
    headerRegex: "^x-(app|metrics)-"
    append: true
```

### Traefik Access Log Configuration

To see the migrated headers in access logs, configure Traefik to log them:

```yaml
accessLog:
  filePath: "/var/log/traefik/access.log"
  format: json
  fields:
    headers:
      names:
        X-App-Metrics: keep
        X-App-Info: keep
        X-Metrics-RequestId: keep
```

## Examples

### Example 1: Move App Metrics Headers

```yaml
http:
  middlewares:
    swapheaders:
      plugin:
        swapheaders:
          responseHeaderToRequestRegex: "^x-(app|metrics)-"
```

**Behavior:**
- Response header `X-App-Metrics: request-count:123` → Moved to request, appears in logs, NOT sent to client
- Response header `X-Metrics-RequestId: req-123` → Moved to request, appears in logs, NOT sent to client
- Response header `X-Other-Header: value` → Remains in response (doesn't match pattern)

### Example 2: Move All Custom Headers

```yaml
http:
  middlewares:
    swapheaders:
      plugin:
        swapheaders:
          responseHeaderToRequestRegex: "^x-internal-"
```

**Behavior:**
- Any header starting with `X-Internal-` will be moved to request headers
- Useful for internal observability headers that shouldn't be exposed

## How It Works

1. **Plugin removes** matching headers sent by the client, so they can't be forged
2. **App sets response headers** (e.g., `X-App-Metrics`, `X-Metrics-RequestId`)
3. **Plugin intercepts** response headers before they're sent
4. **Headers matching regex** are moved to request headers
5. **Headers are removed** from the response
6. **Headers appear in Traefik access logs** (as request headers)
7. **Headers are NOT sent** to the client

The moved headers are added to the request once the response has finished, so the services and middlewares behind the plugin, including [mirrors](https://doc.traefik.io/traefik/routing/services/#mirroring-service), do not receive them.

## Known Limitations

- On protocol upgrades such as WebSocket, `onResponse` rules and `responseHeaderToRequestRegex` do not apply to the `101 Switching Protocols` response, so its headers **do reach the client**.
- On other informational responses, such as `103 Early Hints`, only the rules that take headers out of the response apply: `delete`, and `move` from the response. The final response gets every rule.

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
