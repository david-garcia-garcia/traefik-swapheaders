[Documentation](README.md) › [Examples](examples.md) › Change what the client receives

# Change what the client receives

Rules in `onResponse` that change the response of your service before the client gets it.

## Add and overwrite

### Add security headers

```yaml
http:
  middlewares:
    security-headers:
      plugin:
        swapheaders:
          onResponse:
            - action: set
              target: response
              header: Strict-Transport-Security
              value: 'max-age=31536000'
            - action: set
              target: response
              header: X-Content-Type-Options
              value: nosniff
```

| Who | Headers |
| --- | --- |
| Client receives | `Strict-Transport-Security: max-age=31536000`<br>`X-Content-Type-Options: nosniff` |

### Overwrite a header of the service

```yaml
http:
  middlewares:
    override-cache:
      plugin:
        swapheaders:
          onResponse:
            - action: set
              target: response
              header: Cache-Control
              value: no-store
```

| Who | Headers |
| --- | --- |
| Service responds with | `Cache-Control: public, max-age=60` |
| Client receives | `Cache-Control: no-store` |

### Add a header only when the service sends none

The response has no original copy, so keep the value in another header while the default is written. The last rule does nothing when there was no value.

```yaml
http:
  middlewares:
    default-cache:
      plugin:
        swapheaders:
          onResponse:
            - action: move
              from: response
              to: response
              header: Cache-Control
              toHeader: X-Kept
            - action: set
              target: response
              header: Cache-Control
              value: no-cache
            - action: move
              from: response
              to: response
              header: X-Kept
              toHeader: Cache-Control
```

With the header:

| Who | Headers |
| --- | --- |
| Service responds with | `Cache-Control: max-age=60` |
| Client receives | `Cache-Control: max-age=60` |
| Client does not receive | `X-Kept` |

Without it:

| Who | Headers |
| --- | --- |
| Client receives | `Cache-Control: no-cache` |
| Client does not receive | `X-Kept` |

### Add another cookie

`Set-Cookie` needs one header for each cookie, so use `append: true` without `separator`.

```yaml
http:
  middlewares:
    add-cookie:
      plugin:
        swapheaders:
          onResponse:
            - action: set
              target: response
              header: Set-Cookie
              value: 'region=eu; Path=/'
              append: true
```

| Who | Headers |
| --- | --- |
| Service responds with | `Set-Cookie: session=abc` |
| Client receives | `Set-Cookie: session=abc`<br>`Set-Cookie: region=eu; Path=/` |

### Join a value to a list

```yaml
http:
  middlewares:
    join-vary:
      plugin:
        swapheaders:
          onResponse:
            - action: set
              target: response
              header: Vary
              value: X-Tenant
              append: true
              separator: ', '
```

| Who | Headers |
| --- | --- |
| Service responds with | `Vary: Accept-Language` |
| Client receives | `Vary: Accept-Language, X-Tenant` |

## Hide

### Hide the software of the service

One rule for several exact names.

```yaml
http:
  middlewares:
    hide-software:
      plugin:
        swapheaders:
          onResponse:
            - action: delete
              target: response
              headerRegex: '^(server|x-powered-by|x-aspnet-version)$'
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Powered-By: PHP/8.5`<br>`X-AspNet-Version: 4.0` |
| Client does not receive | `Server`<br>`X-Powered-By`<br>`X-AspNet-Version` |

### Hide one header

```yaml
http:
  middlewares:
    hide-header:
      plugin:
        swapheaders:
          onResponse:
            - action: delete
              target: response
              header: X-Internal-Node
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Internal-Node: node-3`<br>`X-Public: 1` |
| Client receives | `X-Public: 1` |
| Client does not receive | `X-Internal-Node` |

## Change the value

### Add attributes to the cookies

`$` as the pattern adds text at the end of each value.

```yaml
http:
  middlewares:
    secure-cookies:
      plugin:
        swapheaders:
          onResponse:
            - action: replace
              target: response
              header: Set-Cookie
              pattern: '$'
              replacement: '; Secure; SameSite=Lax'
```

| Who | Headers |
| --- | --- |
| Service responds with | `Set-Cookie: a=1`<br>`Set-Cookie: b=2; Path=/` |
| Client receives | `Set-Cookie: a=1; Secure; SameSite=Lax`<br>`Set-Cookie: b=2; Path=/; Secure; SameSite=Lax` |

### Correct the address of a redirect

For services that answer with their internal address.

```yaml
http:
  middlewares:
    fix-location:
      plugin:
        swapheaders:
          onResponse:
            - action: replace
              target: response
              header: Location
              pattern: '^http://internal:8080/'
              replacement: 'https://app.example/'
```

| Who | Headers |
| --- | --- |
| Service responds with | `Location: http://internal:8080/login` |
| Client receives | `Location: https://app.example/login` |

### Hide secrets inside several headers

```yaml
http:
  middlewares:
    mask-tokens:
      plugin:
        swapheaders:
          onResponse:
            - action: replace
              target: response
              headerRegex: '^x-debug-'
              pattern: 'token=[^&]*'
              replacement: 'token=***'
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Debug-Url: /a?token=s3cret&b=1`<br>`X-Debug-Next: /b?token=0ther` |
| Client receives | `X-Debug-Url: /a?token=***&b=1`<br>`X-Debug-Next: /b?token=***` |

### Change to lower or upper case

```yaml
http:
  middlewares:
    response-case:
      plugin:
        swapheaders:
          onResponse:
            - action: case
              target: response
              header: X-Cache
              value: lower
            - action: case
              target: response
              headerRegex: '^x-currency-'
              value: upper
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Cache: HIT`<br>`X-Currency-Code: eur` |
| Client receives | `X-Cache: hit`<br>`X-Currency-Code: EUR` |

## Rename, copy and combine

### Rename a header

```yaml
http:
  middlewares:
    rename-response:
      plugin:
        swapheaders:
          onResponse:
            - action: move
              from: response
              to: response
              header: X-Total
              toHeader: X-Total-Count
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Total: 120` |
| Client receives | `X-Total-Count: 120` |
| Client does not receive | `X-Total` |

### Keep an old name for old clients

```yaml
http:
  middlewares:
    copy-response:
      plugin:
        swapheaders:
          onResponse:
            - action: copy
              from: response
              to: response
              header: RateLimit-Remaining
              toHeader: X-RateLimit-Remaining
```

| Who | Headers |
| --- | --- |
| Service responds with | `RateLimit-Remaining: 9` |
| Client receives | `RateLimit-Remaining: 9`<br>`X-RateLimit-Remaining: 9` |

### Collect headers into one

```yaml
http:
  middlewares:
    collect-response:
      plugin:
        swapheaders:
          onResponse:
            - action: move
              from: response
              to: response
              headerRegex: '^x-timing-'
              toHeader: Server-Timing
              append: true
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Timing-Db: db;dur=12`<br>`X-Timing-App: app;dur=30` |
| Client receives | `Server-Timing: app;dur=30`<br>`Server-Timing: db;dur=12` |
| Client does not receive | `X-Timing-Db`<br>`X-Timing-App` |
