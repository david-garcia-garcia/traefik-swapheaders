[Documentation](README.md) › How it works

# How it works

A rule says **when** it runs and **which headers** it uses. They are two different things, and each rule says both.

![Animated diagram. onRequest rules run before the service is called and onResponse rules before the client gets the response. The access log is written at the end.](../assets/diagrams/request.svg)

## When a rule runs

The list is the moment:

- `onRequest` rules run before the service is called.
- `onResponse` rules run before the response is sent to the client.

Each list runs in the written order, and each rule sees what the previous ones did. A rule can also have [conditions](configuration.md#conditions), such as the status code of the response.

## Which headers it uses

`target`, `from` and `to` are the headers:

| Headers | What they are | In `onRequest` | In `onResponse` |
| --- | --- | --- | --- |
| `request` | The request, with the changes of the rules that already ran | Read and write. The service and the access log get the changes | Read and write. The access log and the middlewares before the plugin get the changes, but not the service, which already has the request |
| `response` | The response, with the changes of the rules that already ran | Not available | Read and write. The client gets the changes |
| `originalRequest` | The request as it reached the plugin, before any rule | Read | Read |

So a rule in `onResponse` can change the response, or what is logged about the request:

- [`target: response`](examples-response.md) changes what the client receives.
- [`target: request`](examples-logging.md) changes what the access log records.

`originalRequest` keeps the values that an `onRequest` rule deleted or changed, and that a later middleware may have changed too.

## Order of the middlewares

A router runs its middlewares in the order of its list for the request, and in the opposite order for the response. The rules only see what has reached the plugin.

![Animated diagram. The request goes through the first middleware, the plugin and the last one. The response comes back in the opposite order.](../assets/diagrams/order.svg)

- To use a **request** header that another middleware adds, such as `forwardAuth`, put the plugin [after it](examples-setup.md#use-the-headers-of-an-authentication-service).
- To change a **response** header that another middleware adds, put the plugin [before it](examples-setup.md#change-the-response-headers-of-another-middleware).
- `originalRequest` has the changes of the middlewares before the plugin. It is not always what the client sent.

## Host

The host of a request is not a normal header, so it has its own rules:

- Use it by its name: `header: Host` or `toHeader: Host`. `headerRegex` never matches it, so a broad pattern cannot change it by accident.
- It can only be changed in `onRequest`. In `onResponse` it can be read.
- It has a single value. `append` needs `separator`, and only the first of several values is used.
- The host in the access log does not change, because Traefik reads it before.

See the [examples](examples-request.md#host).

## Which responses have the rules

`onResponse` rules run on every final response that goes through the plugin: any status, an empty body, a middleware after the plugin that rejects the request, and the `502` of Traefik when the service is down. There are three special cases:

- **`103 Early Hints`** and other informational responses: rules change and remove the headers of that response, but do not add any, and nothing is logged. The final response gets every rule, with its own headers.
- **`101 Switching Protocols`**, such as WebSocket: `onResponse` rules do not apply. The headers of that response **do reach the client**.
- **Trailers**, the headers that a service sends after the body: rules change and remove them, but do not add any, and nothing is logged. Conditions see the headers of the response too.

## Headers that clients send

A client can send any header, with any value. Keep this in mind when a service trusts one:

- **Always set or delete the headers that your services trust.** A rule with `onlyIfMissing`, or with a [condition](configuration.md#conditions) on a request header, leaves the choice to the client. Conditions are not access control.
- **`X_Tenant` is not `X-Tenant`.** Some servers, such as the ones for PHP or Python (WSGI), give both names to the application as the same one. If yours does, delete both before you set the header: `headerRegex: ^x[-_]tenant$`.

## Logged values

The access log reads the request headers when the response has finished. That is why a rule can log something that the service said. Services, middlewares and [mirrors](https://doc.traefik.io/traefik/routing/services/#mirroring-service) behind the plugin do not get those headers.

> [!WARNING]
> **A client can send the header too**
>
> A client that sends `X-App-User` has its own value logged, unless an `onRequest` rule deletes it. The plugin logs a warning at startup when a rule writes a response header to the request and it cannot find that `delete` rule. See [the example](examples-logging.md#log-a-response-header-and-hide-it-from-the-client).

- **The service does not receive the deleted headers.** This includes the ones that Traefik adds: a pattern as broad as `^x-` also deletes `X-Forwarded-For` and `X-Real-Ip`. Use a pattern that only matches your own headers.
- **Only requests that reach the plugin are protected.** If an earlier middleware rejects the request, or no router matches it, the headers of the client are logged as sent. Put the plugin first, or attach it to the entry point to cover every router.
