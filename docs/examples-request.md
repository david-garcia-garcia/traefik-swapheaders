[Documentation](README.md) › [Examples](examples.md) › Change what the service receives

# Change what the service receives

Rules in `onRequest` that change the request before your service gets it. The access log gets the same changes.

## Add and overwrite

### Add a header

`set` creates the header, or overwrites the one the client sent.

```yaml
http:
  middlewares:
    add-header:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Environment
              value: production
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Environment: test` |
| Service receives | `X-Environment: production` |
| Access log has | `X-Environment: production` |

### Add a header only when it is missing

`onlyIfMissing: true` leaves alone a header that already exists, even with an empty value.

```yaml
http:
  middlewares:
    default-value:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Tenant
              value: public
              onlyIfMissing: true
```

With the header:

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: acme` |
| Service receives | `X-Tenant: acme` |

Without it:

| Who | Headers |
| --- | --- |
| Service receives | `X-Tenant: public` |

### Use the first header that exists

Each `copy` only writes when the previous ones found nothing. The first rule removes the value of the client, which could be false.

```yaml
http:
  middlewares:
    first-header:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Client-Address
            - action: copy
              from: request
              to: request
              header: CF-Connecting-IP
              toHeader: X-Client-Address
              onlyIfMissing: true
            - action: copy
              from: request
              to: request
              header: True-Client-IP
              toHeader: X-Client-Address
              onlyIfMissing: true
```

With both headers:

| Who | Headers |
| --- | --- |
| Client sends | `CF-Connecting-IP: 192.0.2.1`<br>`True-Client-IP: 192.0.2.2`<br>`X-Client-Address: 192.0.2.3` |
| Service receives | `X-Client-Address: 192.0.2.1` |

With the second one:

| Who | Headers |
| --- | --- |
| Client sends | `True-Client-IP: 192.0.2.2` |
| Service receives | `X-Client-Address: 192.0.2.2` |

### Add another value

`append: true` keeps the values that are already there. The service gets the header twice.

```yaml
http:
  middlewares:
    append-value:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Feature
              value: new-checkout
              append: true
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Feature: dark-mode` |
| Service receives | `X-Feature: dark-mode`<br>`X-Feature: new-checkout` |

### Join a value to the existing one

With `append: true` and `separator`, everything ends in one value. Here, one more cookie.

```yaml
http:
  middlewares:
    join-value:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: Cookie
              value: 'source=proxy'
              append: true
              separator: '; '
```

| Who | Headers |
| --- | --- |
| Client sends | `Cookie: theme=dark` |
| Service receives | `Cookie: theme=dark; source=proxy` |

### Add a header only in some requests

`when` has the conditions of the rule. This one needs a header whose value matches `pattern`. The first rule removes the value that the client could send.

```yaml
http:
  middlewares:
    plan-by-tenant:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Plan
            - action: set
              target: request
              header: X-Plan
              value: premium
              when:
                - from: request
                  header: X-Tenant
                  pattern: '^(acme|globex)$'
```

When it matches:

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: acme` |
| Service receives | `X-Plan: premium` |

When it does not:

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: other`<br>`X-Plan: premium` |
| Service does not receive | `X-Plan` |

## Delete

### Delete a header

The name can be in any case.

```yaml
http:
  middlewares:
    delete-header:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Debug
```

| Who | Headers |
| --- | --- |
| Client sends | `x-debug: 1`<br>`X-Debug: 2` |
| Service does not receive | `X-Debug` |
| Access log does not have | `X-Debug` |

### Delete several headers

`headerRegex` selects by name. Start it with `^` so that it does not match in the middle of a name.

```yaml
http:
  middlewares:
    delete-many:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              headerRegex: '^x-internal-'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Internal-User: admin`<br>`X-Internal-Role: root`<br>`My-X-Internal-Id: 7` |
| Service does not receive | `X-Internal-User`<br>`X-Internal-Role` |
| Service receives | `My-X-Internal-Id: 7` |

### Keep only the headers you know

Delete a whole family, and take back from `originalRequest` the ones you want. The headers that Traefik adds, such as `X-Forwarded-For`, need to be in the second rule too.

```yaml
http:
  middlewares:
    allow-list:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              headerRegex: '^x-'
            - action: copy
              from: originalRequest
              to: request
              headerRegex: '^x-(forwarded-.*|real-ip|request-id)$'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Request-Id: abc`<br>`X-Is-Admin: true` |
| Service receives | `X-Request-Id: abc`<br>`X-Forwarded-Proto: http` |
| Service does not receive | `X-Is-Admin` |

## Change the value

### Remove part of a value

Every match of `pattern` is removed when there is no `replacement`. `(?i)` ignores the case.

```yaml
http:
  middlewares:
    remove-part:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              header: X-Tags
              pattern: '(?i)internal,? ?'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Tags: beta, Internal, eu` |
| Service receives | `X-Tags: beta, eu` |

### Rewrite a value with groups

`${1}` is the first group of `pattern`. All the matches in all the values change.

```yaml
http:
  middlewares:
    rewrite-groups:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              header: X-Version
              pattern: 'v(\d+)\.(\d+)'
              replacement: '${1}-${2}'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Version: v2.14` |
| Service receives | `X-Version: 2-14` |

### Change the same text in several headers

`headerRegex` works with every action except `set`.

```yaml
http:
  middlewares:
    replace-many:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              headerRegex: '^x-(source|target)-url$'
              pattern: '^http:'
              replacement: 'https:'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Source-Url: http://a.example`<br>`X-Target-Url: http://b.example` |
| Service receives | `X-Source-Url: https://a.example`<br>`X-Target-Url: https://b.example` |

### Change to lower or upper case

`value` is `lower` or `upper`. Only the value changes, not the name.

```yaml
http:
  middlewares:
    change-case:
      plugin:
        swapheaders:
          onRequest:
            - action: case
              target: request
              header: X-Tenant
              value: lower
            - action: case
              target: request
              headerRegex: '^x-country-'
              value: upper
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: ACME`<br>`X-Country-Code: es` |
| Service receives | `X-Tenant: acme`<br>`X-Country-Code: ES` |

## Rename, copy and combine

### Rename a header

`move` with the same set in `from` and `to`. Every value goes to the new name.

```yaml
http:
  middlewares:
    rename-header:
      plugin:
        swapheaders:
          onRequest:
            - action: move
              from: request
              to: request
              header: X-User
              toHeader: X-Account
```

| Who | Headers |
| --- | --- |
| Client sends | `X-User: ana` |
| Service receives | `X-Account: ana` |
| Service does not receive | `X-User` |

### Rename a header unless the new one exists

For clients that change to the new name little by little. When the new header exists, the rule does nothing, and the old one stays.

```yaml
http:
  middlewares:
    rename-if-missing:
      plugin:
        swapheaders:
          onRequest:
            - action: move
              from: request
              to: request
              header: X-Auth-Token
              toHeader: X-Api-Key
              onlyIfMissing: true
```

An old client:

| Who | Headers |
| --- | --- |
| Client sends | `X-Auth-Token: old` |
| Service receives | `X-Api-Key: old` |
| Service does not receive | `X-Auth-Token` |

A client that sends both:

| Who | Headers |
| --- | --- |
| Client sends | `X-Auth-Token: old`<br>`X-Api-Key: new` |
| Service receives | `X-Api-Key: new`<br>`X-Auth-Token: old` |

### Copy a header to another name

For services that read different names.

```yaml
http:
  middlewares:
    copy-header:
      plugin:
        swapheaders:
          onRequest:
            - action: copy
              from: request
              to: request
              header: X-Request-Id
              toHeader: X-Correlation-Id
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Request-Id: abc` |
| Service receives | `X-Request-Id: abc`<br>`X-Correlation-Id: abc` |

### Join two headers into one

The first rule writes the header and the second one joins its value.

```yaml
http:
  middlewares:
    join-headers:
      plugin:
        swapheaders:
          onRequest:
            - action: move
              from: request
              to: request
              header: X-First-Name
              toHeader: X-Full-Name
            - action: move
              from: request
              to: request
              header: X-Last-Name
              toHeader: X-Full-Name
              append: true
              separator: ' '
```

| Who | Headers |
| --- | --- |
| Client sends | `X-First-Name: Ana`<br>`X-Last-Name: Ruiz` |
| Service receives | `X-Full-Name: Ana Ruiz` |
| Service does not receive | `X-First-Name`<br>`X-Last-Name` |

### Collect headers into one

With `headerRegex`, `toHeader` gets the values of every match, in the order of the names. Without `separator`, each one is a separate value.

```yaml
http:
  middlewares:
    collect-headers:
      plugin:
        swapheaders:
          onRequest:
            - action: move
              from: request
              to: request
              headerRegex: '^x-role-'
              toHeader: X-Roles
              append: true
              separator: ','
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Role-B: editor`<br>`X-Role-A: admin` |
| Service receives | `X-Roles: admin,editor` |
| Service does not receive | `X-Role-A`<br>`X-Role-B` |

### Turn an API key into a bearer token

`^` as the pattern adds text at the start of the value, and `$` at the end.

```yaml
http:
  middlewares:
    api-key-to-bearer:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              header: X-Api-Key
              pattern: '^'
              replacement: 'Bearer '
            - action: move
              from: request
              to: request
              header: X-Api-Key
              toHeader: Authorization
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Api-Key: s3cret` |
| Service receives | `Authorization: Bearer s3cret` |
| Service does not receive | `X-Api-Key` |

### Read one cookie

Copy the whole header, and keep only the value of the cookie. The part after the last `|` leaves the header empty when the cookie is not there.

```yaml
http:
  middlewares:
    cookie-to-header:
      plugin:
        swapheaders:
          onRequest:
            - action: copy
              from: request
              to: request
              header: Cookie
              toHeader: X-Session
            - action: replace
              target: request
              header: X-Session
              pattern: '^(?:(?:.*; ?)?session=([^;]*).*|.*)$'
              replacement: '${1}'
```

| Who | Headers |
| --- | --- |
| Client sends | `Cookie: theme=dark; session=abc; lang=es` |
| Service receives | `Cookie: theme=dark; session=abc; lang=es`<br>`X-Session: abc` |

Without the cookie:

| Who | Headers |
| --- | --- |
| Client sends | `Cookie: theme=dark; my-session=abc` |
| Service receives | `X-Session:` |

## Host

### Send another host

For services that expect their own name. The host in the access log does not change, because Traefik reads it before.

```yaml
http:
  middlewares:
    set-host:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: Host
              value: internal.example
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: app.example` |
| Service receives | `Host: internal.example` |

### Change part of the host

```yaml
http:
  middlewares:
    replace-host:
      plugin:
        swapheaders:
          onRequest:
            - action: replace
              target: request
              header: Host
              pattern: '^www\.'
              replacement: origin.
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: www.app.example` |
| Service receives | `Host: origin.app.example` |

### Write the host in lower case

```yaml
http:
  middlewares:
    lower-host:
      plugin:
        swapheaders:
          onRequest:
            - action: case
              target: request
              header: Host
              value: lower
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: App.Example` |
| Service receives | `Host: app.example` |

### Take the host from a header, and keep the original

`Host` can be the header a rule reads and the one it writes.

```yaml
http:
  middlewares:
    host-from-header:
      plugin:
        swapheaders:
          onRequest:
            - action: copy
              from: request
              to: request
              header: Host
              toHeader: X-Original-Host
            - action: move
              from: request
              to: request
              header: X-Tenant-Host
              toHeader: Host
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: app.example`<br>`X-Tenant-Host: acme.example` |
| Service receives | `Host: acme.example`<br>`X-Original-Host: app.example` |

### Send the address of the service

Without a host, Traefik uses the address of the service.

```yaml
http:
  middlewares:
    delete-host:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: Host
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: app.example` |
| Service receives | `Host: response-header-test-service:8082` |

`response-header-test-service:8082` is the service of the tests of this repository.
