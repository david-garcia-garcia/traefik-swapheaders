# Explore
## Concepts
- `Config` / `Plugin` (`plugin.go`): decodes the configuration and wires the chain. Keeps the legacy options.
- `rules` (new, `pkg/rules/`): validates the configured rules and applies them to header sets. No HTTP plumbing.
- `interceptor` (`pkg/interceptor/`): owns when the phases run, header isolation, 1xx, streaming and upgrades. It has one production caller, `plugin.go`, and two unit tests in `zzz_plugin_test.go` (roots searched: the whole repository).

```
client -> [originalRequest copy] -> onRequest rules -> next handler
client <- onResponse rules <- response headers
                 |-> request writes -> access log, once the next handler has returned
```

- Reproduce: a throwaway plugin in Traefik v3.8.3 (Yaegi v1, its default runtime).
  - A list of structs decodes from the file provider and from Docker labels, and a regex with a comma is kept whole.
  - Misspelled fields are dropped silently: `pkg/plugins/middlewareyaegi.go` builds the mapstructure decoder without `ErrorUnused`. A field tagged `mapstructure:",remain"` receives them.
  - Changing `req.Host` changes the Host that the backend gets. An empty one makes Traefik send the server address.
- Traefik's access log keeps a reference to the request header map, and reads the host before the plugin runs (`pkg/middlewares/accesslog/logger.go`). The original map must be updated in place, and a Host change never shows in `RequestHost`.

## Decisions
- Rules run on copies of the header sets, and the original request map is updated only after the next handler returns, as today.
- In `onResponse`, writes to the request are recorded and applied last, so headers changed by later middlewares are kept unless a rule overwrites them.
- `Host` is one more entry of the request header set while the rules run, and it is taken out before the next handler is called.
- Legacy options become ordinary rules that run first.
- Rejected: capture a request value at the position of the rule, as proposed in htransformation PR 127. A rule would then act in a phase other than its own.
- Rejected: read the live request headers in `onResponse`. Another goroutine can be using that map.
- Live contract: yes, new spec `core_middleware_headers_rules`.

## Open questions
- Q: What happens with an unknown key next to `onRequest`, outside the rules?
  Rank: additive asked — new check; requirement "Unknown actions, missing fields and fields that do not belong to the action fail"
  Decision: assumed — log a warning instead of failing, because existing configurations may still hold removed options such as the old debug mode. Unknown keys inside a rule do fail.
  By: explore
- Q: Can an `onResponse` rule change the request Host?
  Rank: additive asked — new rule surface; requirement line on `Host`
  Decision: assumed — configuration error. The backend already got the request and the access log already read the host, so the rule would have no effect. Reading it is allowed.
  By: explore
- Q: Who owns the client-sent value of a header?
  Rank: additive asked — new header set; requirement line on `originalRequest`
  Decision: resolved — `originalRequest` is what reaches the plugin. An earlier middleware may already have changed it, and the plugin does not reconstruct it.
  By: explore
- Q: Does a `set` accept an empty value?
  Rank: additive asked — new action; requirement action table
  Decision: assumed — no. An empty value cannot be told apart from a missing one, and `delete` covers the job.
  By: explore
