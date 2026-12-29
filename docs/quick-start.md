[Documentation](README.md) › Quick start

# Quick start

Install the plugin, add one middleware, and check what the service and the client get.

- [Install](#install)
- [Add a first middleware](#add-a-first-middleware)
- [Check it](#check-it)
- [Try it locally](#try-it-locally)
- [Before production](#before-production)

## Install

The plugin is tested with **Traefik v3.8.3**, with Yaegi v1 (the default) and Yaegi v2. Versions before v2.11.1 cannot load it, because they do not have the Go `log/slog` package.

> [!IMPORTANT]
> The rules of this site need a version later than `v1.0.0-beta.1`. That one has other options, and does not know the rules.

### From the plugin catalog

In the static configuration of Traefik, with the version you want from the [releases](https://github.com/david-garcia-garcia/traefik-swapheaders/releases):

```yaml
experimental:
  plugins:
    swapheaders:
      moduleName: github.com/david-garcia-garcia/traefik-swapheaders
      version: vX.Y.Z
```

### From a local copy

```yaml
experimental:
  localPlugins:
    swapheaders:
      moduleName: github.com/david-garcia-garcia/traefik-swapheaders
```

Put the code in the folder of local plugins, relative to the working directory of Traefik:

```text
plugins-local/src/github.com/david-garcia-garcia/traefik-swapheaders
```

## Add a first middleware

This one tells the service which environment it is in, and hides the software of the service from the client:

```yaml
http:
  middlewares:
    my-headers:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Environment
              value: production
          onResponse:
            - action: delete
              target: response
              header: Server
  routers:
    app:
      rule: Host(`app.example.com`)
      service: app
      middlewares:
        - my-headers
```

`swapheaders` is the name you gave the plugin in the static configuration.

## Check it

```bash
curl -i https://app.example.com
```

The response has no `Server` header. If the router answers 404, a rule is not valid and Traefik has not loaded the middleware: the Traefik log and dashboard say [which rule and why](configuration.md#errors).

To see each rule that runs, use [`logLevel: debug`](examples-setup.md#see-what-the-rules-do).

## Try it locally

The `docker-compose.yml` file of this repository starts Traefik with the plugin and every example of this site. It needs Docker with Compose:

```bash
git clone https://github.com/david-garcia-garcia/traefik-swapheaders
cd traefik-swapheaders
docker compose up -d
```

Each example is on `/examples/` and the name of its middleware. The service answers with the headers it received, and `h` adds a header to its response:

```bash
curl -i -H "X-Environment: test" http://localhost:8000/examples/add-header
curl -i "http://localhost:8000/examples/hide-header?h=X-Internal-Node:node-3"
```

This is the access log:

```bash
docker exec traefik tail -n 1 /var/log/traefik/access.log
```

## Before production

> [!WARNING]
> **Do not run Traefik middlewares as Yaegi plugins in production.**
>
> Traefik's plugin system interprets plugins at request time. For production traffic, compile the middleware into the Traefik binary instead: see [traefik-with-plugins](https://github.com/david-garcia-garcia/traefik-with-plugins). The [benchmarks](benchmarks.md) show the cost of the interpreter. Discussion: [Traefik #12213](https://github.com/traefik/traefik/issues/12213).

- Clients cannot forge the headers that you log: see [Log a response header and hide it from the client](examples-logging.md#log-a-response-header-and-hide-it-from-the-client).
- The middleware is in [the right place of the list](how-it-works.md#order-of-the-middlewares).
- Regular expressions for names start with `^`, so that they do not match more headers than you want.
