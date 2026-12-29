[Documentation](README.md) › [Examples](examples.md) › Combine middlewares and write the rules in other formats

# Combine middlewares and write the rules in other formats

The rules are the same in every format. A router runs its middlewares in the order of its list for the request, and in the opposite order for the response.

## With other middlewares

### Use the headers of an authentication service

Put the plugin **after** `authenticated` in the router, because rules only see what earlier middlewares did to the request.

```yaml
http:
  middlewares:
    authenticated:
      forwardAuth:
        address: http://auth/verify
        authResponseHeaders: [X-Auth-User]
    auth-user:
      plugin:
        swapheaders:
          onRequest:
            - action: move
              from: request
              to: request
              header: X-Auth-User
              toHeader: X-User-Id
          onResponse:
            - action: copy
              from: request
              to: response
              header: X-User-Id
```

With `middlewares: [authenticated, auth-user]` in the router, and an authentication service that answers `X-Auth-User: 42`:

| Who | Headers |
| --- | --- |
| Service receives | `X-User-Id: 42` |
| Service does not receive | `X-Auth-User` |
| Client receives | `X-User-Id: 42` |

### Change the response headers of another middleware

Put the plugin **before** `app-headers`, because the response goes through the list in the opposite order.

```yaml
http:
  middlewares:
    allow-frames:
      plugin:
        swapheaders:
          onResponse:
            - action: delete
              target: response
              header: X-Frame-Options
    app-headers:
      headers:
        customResponseHeaders:
          X-Frame-Options: DENY
```

With `middlewares: [allow-frames, app-headers]` in the router:

| Who | Headers |
| --- | --- |
| Client does not receive | `X-Frame-Options` |

### Share rules between routers

Use the plugin several times in a router: the common rules in one middleware, and the ones of each application in another.

```yaml
http:
  middlewares:
    common-rules:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Path
              value: common
              append: true
              separator: ', '
          onResponse:
            - action: set
              target: response
              header: X-Path
              value: common
              append: true
              separator: ', '
    shop-rules:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Path
              value: shop
              append: true
              separator: ', '
          onResponse:
            - action: set
              target: response
              header: X-Path
              value: shop
              append: true
              separator: ', '
```

With `middlewares: [common-rules, shop-rules]` in the router:

| Who | Headers |
| --- | --- |
| Service receives | `X-Path: common, shop` |
| Client receives | `X-Path: shop, common` |

## Other formats

### YAML file

```yaml
http:
  middlewares:
    format-yaml:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              header: X-Version
              pattern: '^v(\d+)$'
              replacement: '${1}'
            - action: set
              target: request
              header: X-Version
              value: stable
              append: true
              separator: '-'
          onResponse:
            - action: delete
              target: response
              header: Server
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Version: v2` |
| Service receives | `X-Version: 2-stable` |
| Client does not receive | `Server` |

### Docker labels

The number in brackets is the position of the rule. In Docker Compose, write `$$` for each `$`. Inside double quotes, write `\\` for each `\`.

```yaml
labels:
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[0].action=replace"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[0].target=request"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[0].header=X-Version"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[0].pattern=^v(\\d+)$$"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[0].replacement=$${1}"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].action=set"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].target=request"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].header=X-Version"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].value=stable"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].append=true"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onRequest[1].separator=-"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onResponse[0].action=delete"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onResponse[0].target=response"
  - "traefik.http.middlewares.format-labels.plugin.swapheaders.onResponse[0].header=Server"
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Version: v2` |
| Service receives | `X-Version: 2-stable` |
| Client does not receive | `Server` |

### TOML file

Use single quotes, so that the regular expressions need no escapes.

```toml
[[http.middlewares.format-toml.plugin.swapheaders.onRequest]]
  action = 'replace'
  target = 'request'
  header = 'X-Version'
  pattern = '^v(\d+)$'
  replacement = '${1}'

[[http.middlewares.format-toml.plugin.swapheaders.onRequest]]
  action = 'set'
  target = 'request'
  header = 'X-Version'
  value = 'stable'
  append = true
  separator = '-'

[[http.middlewares.format-toml.plugin.swapheaders.onResponse]]
  action = 'delete'
  target = 'response'
  header = 'Server'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Version: v2` |
| Service receives | `X-Version: 2-stable` |
| Client does not receive | `Server` |

## Find problems

### See what the rules do

With `logLevel: debug`, the Traefik log has a line for each rule that changed something, with the names of the headers and not their values.

```yaml
http:
  middlewares:
    debug-rules:
      plugin:
        swapheaders:
          logLevel: debug
          logFormat: json
          onRequest:
            - action: delete
              target: request
              headerRegex: '^x-tmp-'
            - action: delete
              target: request
              header: X-Missing
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Tmp-A: 1` |
| Service does not receive | `X-Tmp-A` |

The line has `"rule":"onRequest[0]"` and `"headers":["X-Tmp-A"]`. The second rule found nothing, so it has no line.
