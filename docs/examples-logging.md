[Documentation](README.md) › [Examples](examples.md) › Decide what the access log records

# Decide what the access log records

The Traefik access log records the request headers after the response has finished. A rule in `onResponse` with `target: request` or `to: request` changes only what is logged: the service already has the request.

Traefik does not log headers by default. Keep the ones you need in the static configuration:

```yaml
accessLog:
  format: json
  fields:
    headers:
      names:
        X-App-User: keep
```

They appear with a prefix, such as `request_X-App-User`. When a header has several values, the log joins them with a comma.

## Identify each request

This does not need the plugin. With its `tracing` option, Traefik gives each request an ID, sends it to the service in the [`traceparent`](https://www.w3.org/TR/trace-context/) header, and records it in the access log as `trace_id`. In the static configuration:

```yaml
tracing:
  sampleRate: 0 # create the IDs, but do not send the traces that start here to a collector
```

- When the client sends a valid `traceparent`, Traefik keeps its trace ID. If it is marked as sampled, Traefik also tries to send the trace to the collector, even with `sampleRate: 0`.
- Do not write `traceparent` with a rule: Traefik replaces it when tracing is on.
- Rules cannot return this ID to the client, because Traefik writes the header after the middlewares. To return an ID that the client sends, see [Return the request ID](examples-both.md#return-the-request-id).

## Log data of the response

### Log a response header and hide it from the client

The service can log who the user is, or what it cost to respond, without telling the client. The `onRequest` rule matters: without it, a client could send `X-App-User` and choose what is logged.

```yaml
http:
  middlewares:
    log-private:
      plugin:
        swapheaders:
          onRequest:
            - action: delete # clients cannot forge the logged values
              target: request
              headerRegex: '^x-app-'
          onResponse:
            - action: move
              from: response
              to: request
              headerRegex: '^x-app-'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-App-User: forged` |
| Service does not receive | `X-App-User` |
| Service responds with | `X-App-User: 42`<br>`X-App-Cost: 7` |
| Client does not receive | `X-App-User`<br>`X-App-Cost` |
| Access log has | `X-App-User: 42`<br>`X-App-Cost: 7` |

When the service does not send the header, nothing is logged:

| Who | Headers |
| --- | --- |
| Client sends | `X-App-User: forged` |
| Access log does not have | `X-App-User` |

### Log a response header that the client also gets

`copy` instead of `move`.

```yaml
http:
  middlewares:
    log-public:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Cache
          onResponse:
            - action: copy
              from: response
              to: request
              header: X-Cache
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Cache: HIT` |
| Client receives | `X-Cache: HIT` |
| Access log has | `X-Cache: HIT` |

### Log a response header with another name

Useful when the request and the response use the same name.

```yaml
http:
  middlewares:
    log-response-type:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Response-Language
          onResponse:
            - action: copy
              from: response
              to: request
              header: Content-Language
              toHeader: X-Response-Language
```

| Who | Headers |
| --- | --- |
| Client sends | `Content-Language: en` |
| Service responds with | `Content-Language: es` |
| Client receives | `Content-Language: es` |
| Access log has | `Content-Language: en`<br>`X-Response-Language: es` |

### Log several headers in one field

```yaml
http:
  middlewares:
    log-joined:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Timings
          onResponse:
            - action: move
              from: response
              to: request
              headerRegex: '^x-time-'
              toHeader: X-Timings
              append: true
              separator: '; '
```

| Who | Headers |
| --- | --- |
| Service responds with | `X-Time-Db: db=12`<br>`X-Time-App: app=30` |
| Client does not receive | `X-Time-Db`<br>`X-Time-App` |
| Access log has | `X-Timings: app=30; db=12` |

### Log a response header only when there is an error

The last rule hides the header from the client in every response.

```yaml
http:
  middlewares:
    log-error-detail:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-App-Detail
          onResponse:
            - action: copy
              from: response
              to: request
              header: X-App-Detail
              when:
                - from: status
                  pattern: '^5'
            - action: delete
              target: response
              header: X-App-Detail
```

An error:

| Who | Headers |
| --- | --- |
| Response status | `500` |
| Service responds with | `X-App-Detail: database timeout` |
| Client does not receive | `X-App-Detail` |
| Access log has | `X-App-Detail: database timeout` |

Any other response:

| Who | Headers |
| --- | --- |
| Response status | `200` |
| Service responds with | `X-App-Detail: 12 rows` |
| Client does not receive | `X-App-Detail` |
| Access log does not have | `X-App-Detail` |

## Change only what is logged

### Add a mark to the log

Neither the service nor the client gets it.

```yaml
http:
  middlewares:
    log-mark:
      plugin:
        swapheaders:
          onResponse:
            - action: set
              target: request
              header: X-Log-Route
              value: checkout
```

| Who | Headers |
| --- | --- |
| Service does not receive | `X-Log-Route` |
| Client does not receive | `X-Log-Route` |
| Access log has | `X-Log-Route: checkout` |

### Hide secrets in the log

The service gets the real value.

```yaml
http:
  middlewares:
    log-redacted:
      plugin:
        swapheaders:
          onResponse:
            - action: replace
              target: request
              header: Authorization
              pattern: '^(\w+) .*'
              replacement: '${1} ***'
```

| Who | Headers |
| --- | --- |
| Client sends | `Authorization: Bearer s3cret` |
| Service receives | `Authorization: Bearer s3cret` |
| Access log has | `Authorization: Bearer ***` |

### Leave headers out of the log

```yaml
http:
  middlewares:
    log-less:
      plugin:
        swapheaders:
          onResponse:
            - action: delete
              target: request
              headerRegex: '^(cookie|x-api-key)$'
```

| Who | Headers |
| --- | --- |
| Client sends | `Cookie: session=abc`<br>`X-Api-Key: s3cret` |
| Service receives | `Cookie: session=abc`<br>`X-Api-Key: s3cret` |
| Access log does not have | `Cookie`<br>`X-Api-Key` |

### Write the logged values in the same way

So that `ACME` and `acme` are the same tenant in your reports.

```yaml
http:
  middlewares:
    log-lower:
      plugin:
        swapheaders:
          onResponse:
            - action: case
              target: request
              header: X-Tenant
              value: lower
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: ACME` |
| Service receives | `X-Tenant: ACME` |
| Access log has | `X-Tenant: acme` |

### Use other names in the log

`move` renames the header in the log, and `copy` keeps both names.

```yaml
http:
  middlewares:
    log-names:
      plugin:
        swapheaders:
          onResponse:
            - action: move
              from: request
              to: request
              header: X-Client
              toHeader: X-Log-Client
            - action: copy
              from: request
              to: request
              header: X-Tenant
              toHeader: X-Log-Tenant
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Client: web`<br>`X-Tenant: acme` |
| Service receives | `X-Client: web`<br>`X-Tenant: acme` |
| Access log has | `X-Log-Client: web`<br>`X-Tenant: acme`<br>`X-Log-Tenant: acme` |
| Access log does not have | `X-Client` |

### Log what the client really sent

`originalRequest` has the values from before the `onRequest` rules.

```yaml
http:
  middlewares:
    log-original:
      plugin:
        swapheaders:
          onRequest:
            - action: set
              target: request
              header: X-Plan
              value: free
          onResponse:
            - action: copy
              from: originalRequest
              to: request
              header: X-Plan
              toHeader: X-Plan-Sent
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Plan: premium` |
| Service receives | `X-Plan: free` |
| Service does not receive | `X-Plan-Sent` |
| Access log has | `X-Plan: free`<br>`X-Plan-Sent: premium` |
