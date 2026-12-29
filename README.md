# 🔄 Traefik SwapHeaders Plugin

[![Documentation](https://img.shields.io/badge/docs-website-4f46e5)](https://david-garcia-garcia.github.io/traefik-swapheaders/)
[![Build Status](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml/badge.svg)](https://github.com/david-garcia-garcia/traefik-swapheaders/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/david-garcia-garcia/traefik-swapheaders)](https://goreportcard.com/report/github.com/david-garcia-garcia/traefik-swapheaders)
[![License](https://img.shields.io/badge/license-Apache%202.0-brightgreen.svg)](LICENSE)

A Traefik plugin that changes request and response headers with ordered rules: set, delete, replace, copy, move or change their case. Rules can also move headers between the response and the request, so that applications add data to the Traefik access logs without sending it to end clients.

<p align="center">
  <a href="https://david-garcia-garcia.github.io/traefik-swapheaders/"><img src="assets/docs-banner.svg" alt="Read the documentation" width="880"></a>
</p>

[![Animated diagram. onRequest rules run before the service is called and onResponse rules before the client gets the response. The access log is written at the end.](assets/diagrams/request.svg)](https://david-garcia-garcia.github.io/traefik-swapheaders/how-it-works/)

## Quick Start

Add the plugin to the static configuration of Traefik, with a version later than `v1.0.0-beta.1`:

```yaml
experimental:
  plugins:
    swapheaders:
      moduleName: github.com/david-garcia-garcia/traefik-swapheaders
      version: vX.Y.Z
```

And a middleware to the dynamic one. Each rule says which headers it uses, and its list says when it runs:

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
          onResponse:
            - action: copy            # but the client gets it back
              from: originalRequest
              to: response
              header: X-Request-Id
            - action: delete
              target: response
              header: Server
```

## Documentation

Everything else is on the **[documentation site](https://david-garcia-garcia.github.io/traefik-swapheaders/)**. Its sources are in [docs/](docs/README.md).

- [Examples](https://david-garcia-garcia.github.io/traefik-swapheaders/examples/) of everything the plugin can do, all of them tested
- [How it works](https://david-garcia-garcia.github.io/traefik-swapheaders/how-it-works/): when rules run, what they can see, and the known limitations
- [Configuration reference](https://david-garcia-garcia.github.io/traefik-swapheaders/configuration/): options, fields and errors
- [Coming from htransformation](https://david-garcia-garcia.github.io/traefik-swapheaders/htransformation/)
- [Benchmarks](https://david-garcia-garcia.github.io/traefik-swapheaders/benchmarks/): what the plugin costs in Traefik
- [Traefik plugin catalog](https://david-garcia-garcia.github.io/traefik-plugin-catalog/): find other plugins, ranked by how well they are maintained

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

If ports 8000 and 8080 are in use, set `TEST_HTTP_PORT` and `TEST_API_PORT` to other ones before starting the services. Set `YAEGI_VERSION` to `v2` to test with that version of Yaegi.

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

1. Merge the changes to `main`.
2. Tag that commit and push the tag:

   ```bash
   git tag v1.0.0-beta.1
   git push origin v1.0.0-beta.1
   ```

The release workflow runs the full CI and then publishes the GitHub release. Tags with a suffix (`-alpha.N`, `-beta.N`, `-rc.N`) are published as pre-releases. Do not move or reuse a published tag: Go module proxies keep the first version they see.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
