# 🔄 Traefik SwapHeaders Plugin

[![Build Status](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml/badge.svg)](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/david-garcia-garcia/traefik-swapheaders)](https://goreportcard.com/report/github.com/david-garcia-garcia/traefik-swapheaders)
[![License](https://img.shields.io/badge/license-Apache%202.0-brightgreen.svg)](LICENSE)

A Traefik plugin that moves response headers to request headers based on a regex pattern. This allows headers to appear in Traefik access logs for observability while preventing them from being sent to end clients.

## Use Case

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
          # REQUIRED: Regular expression to match response header names to move to request
          # Headers matching this pattern will be moved from response to request
          responseHeaderToRequestRegex: "^x-(app|metrics)-"
          
          # Optional: remove matching headers sent by the client (default: true)
          removeMatchingRequestHeaders: true
          
          # Optional: Logging configuration
          logLevel: "info"   # Available: debug, info, warn, error
          logFormat: "text"  # Available: json, text
```

### Forged Request Headers

The access log records request headers, so a client could send a header such as `X-App-Metrics` and have its own value logged as if the app had set it. To prevent this, the plugin removes every request header that matches `responseHeaderToRequestRegex` before calling the app, even if the response then has no matching header.

- **The app does not receive those headers.** This includes the ones Traefik or a previous middleware adds: a pattern as broad as `^x-` also removes `X-Forwarded-For` and `X-Real-Ip`. Use a pattern that only matches your own headers.
- **Only requests that reach the plugin are protected.** Put it first in the middleware chain: if an earlier middleware rejects the request, or no router matches it, the client's headers are logged as sent. Attaching it to the entry point covers every router.
- Set `removeMatchingRequestHeaders: false` if the app needs to receive those headers. Their logged values can then be forged.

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

- On protocol upgrades such as WebSocket, matching headers in the `101 Switching Protocols` response are not moved and **do reach the client**.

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
