[Documentation](README.md) › [Examples](examples.md) › Use the request in the response

# Use the request in the response

Rules in `onResponse` can read the request and write the response, so the client gets back something that it sent or that the service received.

### Return the request ID

The client can find its request in your logs.

```yaml
http:
  middlewares:
    return-id:
      plugin:
        swapheaders:
          onResponse:
            - action: copy
              from: request
              to: response
              header: X-Request-Id
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Request-Id: abc` |
| Service receives | `X-Request-Id: abc` |
| Client receives | `X-Request-Id: abc` |
| Access log has | `X-Request-Id: abc` |

### Return a header that the service does not get

An `onRequest` rule has deleted it, so `request` no longer has it. `originalRequest` does. It also helps when another middleware may change the header.

```yaml
http:
  middlewares:
    return-hidden-id:
      plugin:
        swapheaders:
          onRequest:
            - action: delete
              target: request
              header: X-Request-Id
          onResponse:
            - action: copy
              from: originalRequest
              to: response
              header: X-Request-Id
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Request-Id: abc` |
| Service does not receive | `X-Request-Id` |
| Client receives | `X-Request-Id: abc` |
| Access log does not have | `X-Request-Id` |

### Return what the service received

To see from outside what your other rules do.

```yaml
http:
  middlewares:
    return-received:
      plugin:
        swapheaders:
          onRequest:
            - action: case
              target: request
              header: X-Tenant
              value: lower
          onResponse:
            - action: copy
              from: request
              to: response
              header: X-Tenant
              toHeader: X-Tenant-Received
            - action: copy
              from: originalRequest
              to: response
              header: X-Tenant
              toHeader: X-Tenant-Sent
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Tenant: ACME` |
| Client receives | `X-Tenant-Received: acme`<br>`X-Tenant-Sent: ACME` |

### Return several headers

```yaml
http:
  middlewares:
    return-many:
      plugin:
        swapheaders:
          onResponse:
            - action: copy
              from: request
              to: response
              headerRegex: '^x-trace-'
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Trace-Id: 1`<br>`X-Trace-Span: 2` |
| Client receives | `X-Trace-Id: 1`<br>`X-Trace-Span: 2` |

### Return a header and leave it out of the log

`move` takes it out of the logged request.

```yaml
http:
  middlewares:
    return-unlogged:
      plugin:
        swapheaders:
          onResponse:
            - action: move
              from: request
              to: response
              header: X-Nonce
```

| Who | Headers |
| --- | --- |
| Client sends | `X-Nonce: n0nce` |
| Service receives | `X-Nonce: n0nce` |
| Client receives | `X-Nonce: n0nce` |
| Access log does not have | `X-Nonce` |

### Return the host

```yaml
http:
  middlewares:
    return-host:
      plugin:
        swapheaders:
          onResponse:
            - action: copy
              from: request
              to: response
              header: Host
              toHeader: X-Served-Host
```

| Who | Headers |
| --- | --- |
| Client sends | `Host: app.example` |
| Client receives | `X-Served-Host: app.example` |
