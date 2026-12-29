[README](../README.md) › Documentation

# Documentation

Pick the page for what you want to do.

## Get started

| Page | What it covers |
| --- | --- |
| [Quick start](quick-start.md) | Install the plugin, add a first middleware, try it on your machine |
| [How it works](how-it-works.md) | When rules run, which headers they use, and what they can see |

## Examples

| Page | What it covers |
| --- | --- |
| [Find an example](examples.md) | The list of all of them, by what you want to do |
| [Change what the service receives](examples-request.md) | Add, delete, rewrite, rename and combine request headers, and the host |
| [Change what the client receives](examples-response.md) | Security headers, cookies, redirects, and headers to hide |
| [Decide what the access log records](examples-logging.md) | Log response headers, hide secrets, add marks |
| [Use the request in the response](examples-both.md) | Return request IDs and other values to the client |
| [Combine middlewares and other formats](examples-setup.md) | Authentication, shared rules, Docker labels, TOML, debugging |

## Reference

| Page | What it covers |
| --- | --- |
| [Configuration reference](configuration.md) | Every option, every field of a rule, and the errors |
| [Coming from htransformation](htransformation.md) | The rule that replaces each one of that plugin |
| [Benchmarks](benchmarks.md) | What the plugin costs in Traefik, with Yaegi v2 and v1 |

## Other plugins

The [Traefik plugin catalog](https://david-garcia-garcia.github.io/traefik-plugin-catalog/) lists the plugins that exist, ranked by how well they are maintained.

## Work on this site

The pages are the Markdown files of this folder. Preview or check them with [uv](https://docs.astral.sh/uv/), from the repository root:

```bash
uv run --no-project --with-requirements docs-site/requirements.txt python docs-site/site.py serve
uv run --no-project --with-requirements docs-site/requirements.txt python docs-site/site.py build
```

`build` fails on a broken link. The animated diagrams are drawn by [`docs-site/diagrams.py`](../docs-site/diagrams.py): change that file and run it, not the SVG.

### Add an example

The examples are also tests. The integration tests load every example of the `examples-*.md` pages into Traefik, send the request of its table, and check each row. To add one, write a `###` section with:

1. A `yaml` block that starts with `http:` and `middlewares:`. The name of the middleware must not be used in another example. When there are several, the test runs them in the written order.
2. One or more tables with `Who` and `Headers`, with only the rows you need: *Client sends*, *Service receives*, *Service does not receive*, *Service responds with*, *Response status*, *Client receives*, *Client does not receive*, *Access log has* and *Access log does not have*.

Then add it to [the list](examples.md) and run `./Test-Integration.ps1`.
