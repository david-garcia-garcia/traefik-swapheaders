[README](../README.md) › [Documentation](README.md) › Benchmarks

# Benchmarks

What the plugin costs in a real Traefik, with real HTTP requests. It is measured in the three ways to run it: compiled in the binary of Traefik, and loaded by [Yaegi](https://github.com/traefik/yaegi), the interpreter of Go that Traefik uses for plugins, in its versions 2 and 1.

| | Compiled | Yaegi v2 | Yaegi v1, the default |
| --- | ---: | ---: | ---: |
| Processor time that one rule adds to a request | under 10 µs | 43 to 68 µs | 88 to 137 µs |
| Processor time of each rule after the first | about 0.5 µs | about 5 µs | about 27 µs |
| Requests that a busy Traefik serves, with one rule | more than 80% | about half | about a third |

- **Compile the plugin if Traefik has a lot of traffic.** The cost of one rule is then too small to measure here, like the one of the `headers` middleware of Traefik.
- **With Yaegi, prefer version 2.** It takes about half the time of version 1 with one rule, and less than a quarter with 50. It is still experimental in Traefik.
- **The client hardly notices it when Traefik is not busy**: with one rule and Yaegi v2, half of the responses take less than 0.1 ms more.
- **It matters less when the service is slow.** The one of this test answers at once.

![Bar chart of the processor time that each configuration adds to a request: compiled, with Yaegi v2 and with Yaegi v1. The numbers are in the tables of this page.](../assets/benchmarks/cpu.svg)

## Compiled in Traefik

The plugin is part of the binary of Traefik, and no interpreter runs it. [traefik-with-plugins](https://github.com/david-garcia-garcia/traefik-with-plugins) publishes an image built in this way. With responses of 1 KB:

<!-- results: compiled 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 46 µs | – | 42,863 | 0.37 ms | 0.93 ms |
| `headers` middleware of Traefik, one response header | 56 µs | **9.9 µs** (-13 to 15) | 35,377 | 0.29 ms | 0.79 ms |
| A plugin that does nothing | 45 µs | **-1.5 µs** (-13 to 0.9) | 43,259 | 0.31 ms | 0.72 ms |
| Set one request header | 54 µs | **5.5 µs** (-3.8 to 21) | 34,687 | 0.31 ms | 0.78 ms |
| Set one response header | 55 µs | **4.7 µs** (0.4 to 10) | 34,867 | 0.30 ms | 0.73 ms |
| Move a response header to the access log | 53 µs | **8.5 µs** (-6.7 to 9.7) | 35,620 | 0.30 ms | 1.02 ms |
| Add an attribute to two cookies with a regular expression | 51 µs | **3.3 µs** (-6.2 to 5.7) | 37,727 | 0.31 ms | 0.76 ms |
| Set one response header, with two conditions | 52 µs | **6.6 µs** (6.1 to 10) | 36,813 | 0.30 ms | 0.82 ms |
| Set 10 response headers | 53 µs | **8.1 µs** (-4.6 to 11) | 36,001 | 0.37 ms | 1.05 ms |
| Set 50 response headers | 78 µs | **31 µs** (20 to 36) | 24,488 | 0.33 ms | 1.38 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: compiled 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 329 µs | – | 6,030 | 0.80 ms | 1.69 ms |
| A plugin that does nothing | 340 µs | **10 µs** (0.5 to 61) | 5,841 | 0.80 ms | 1.73 ms |
| Set one request header | 397 µs | **68 µs** (54 to 88) | 4,983 | 0.84 ms | 2.05 ms |
| Set one response header | 343 µs | **13 µs** (9.1 to 39) | 5,797 | 0.99 ms | 2.57 ms |

<!-- end -->

## Yaegi v2

[Yaegi v2](https://doc.traefik.io/traefik/reference/install-configuration/experimental/plugins/#runtime-version) is experimental and not the default. Turn it on for all the plugins in the static configuration of Traefik:

```yaml
experimental:
  defaultRuntimeVersion: v2
```

With responses of 1 KB:

<!-- results: yaegi-v2 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 57 µs | – | 34,400 | 0.32 ms | 1.33 ms |
| `headers` middleware of Traefik, one response header | 51 µs | **-4.4 µs** (-9.4 to -0.3) | 38,045 | 0.30 ms | 0.80 ms |
| A plugin that does nothing | 59 µs | **2.2 µs** (1.3 to 12) | 33,541 | 0.32 ms | 1.48 ms |
| Set one request header | 100 µs | **43 µs** (43 to 50) | 19,809 | 0.37 ms | 1.16 ms |
| Set one response header | 109 µs | **54 µs** (49 to 62) | 17,701 | 0.39 ms | 1.00 ms |
| Move a response header to the access log | 119 µs | **62 µs** (56 to 84) | 16,713 | 0.39 ms | 1.26 ms |
| Add an attribute to two cookies with a regular expression | 128 µs | **67 µs** (67 to 92) | 15,569 | 0.39 ms | 0.92 ms |
| Set one response header, with two conditions | 125 µs | **68 µs** (59 to 74) | 15,035 | 0.40 ms | 1.61 ms |
| Set 10 response headers | 164 µs | **106 µs** (104 to 107) | 12,222 | 0.43 ms | 1.58 ms |
| Set 50 response headers | 376 µs | **322 µs** (315 to 325) | 5,317 | 0.59 ms | 4.42 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v2 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 341 µs | – | 5,835 | 0.78 ms | 1.55 ms |
| A plugin that does nothing | 346 µs | **8.3 µs** (-10 to 13) | 5,679 | 0.83 ms | 1.69 ms |
| Set one request header | 428 µs | **86 µs** (39 to 104) | 4,654 | 1.00 ms | 1.80 ms |
| Set one response header | 490 µs | **150 µs** (147 to 158) | 4,012 | 1.12 ms | 2.76 ms |

<!-- end -->

## Yaegi v1

The version that Traefik uses if you do not choose one. With responses of 1 KB:

<!-- results: yaegi-v1 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 51 µs | – | 37,781 | 0.29 ms | 0.71 ms |
| `headers` middleware of Traefik, one response header | 50 µs | **-2.2 µs** (-5.6 to 2.0) | 37,525 | 0.31 ms | 0.79 ms |
| A plugin that does nothing | 52 µs | **1.9 µs** (-5.5 to 5.0) | 37,191 | 0.30 ms | 0.74 ms |
| Set one request header | 137 µs | **88 µs** (68 to 89) | 14,266 | 0.43 ms | 1.75 ms |
| Set one response header | 165 µs | **117 µs** (94 to 130) | 11,935 | 0.41 ms | 1.33 ms |
| Move a response header to the access log | 232 µs | **175 µs** (170 to 191) | 8,579 | 0.47 ms | 2.70 ms |
| Add an attribute to two cookies with a regular expression | 164 µs | **113 µs** (106 to 131) | 12,059 | 0.44 ms | 1.48 ms |
| Set one response header, with two conditions | 185 µs | **137 µs** (107 to 159) | 10,316 | 0.45 ms | 3.20 ms |
| Set 10 response headers | 414 µs | **360 µs** (357 to 366) | 4,825 | 0.61 ms | 3.77 ms |
| Set 50 response headers | 1,474 µs | **1,423 µs** (1,297 to 1,546) | 1,379 | 2.44 ms | 16.32 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v1 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 327 µs | – | 6,009 | 0.76 ms | 1.80 ms |
| A plugin that does nothing | 344 µs | **17 µs** (2.4 to 43) | 5,712 | 0.84 ms | 3.13 ms |
| Set one request header | 465 µs | **137 µs** (123 to 166) | 4,320 | 0.99 ms | 3.06 ms |
| Set one response header | 681 µs | **343 µs** (318 to 373) | 2,919 | 1.15 ms | 2.28 ms |

<!-- end -->

## How to read the tables

- **Processor time** is what the whole Traefik process uses for each request, with as many requests as it can serve. It is the most reliable number to compare, and the one that decides how many processors you need.
- **Added by the middleware** is the difference with the route without middlewares. Between brackets, the lowest and the highest of all the rounds. With 1 KB, differences of less than about 20 µs are noise, and that is why some are negative. With 1 MB, the ones of less than about 100 µs are: setting a request header takes the same with the `headers` middleware of Traefik.
- **Requests per second** is the most that Traefik serves with two processors and 50 connections.
- **Latency** is what the client waits when Traefik is not busy: 1,000 requests per second with 1 KB, and 200 with 1 MB. It includes the network and the service. With 50 rules and Yaegi v1, that is already more than 70% of what Traefik can serve.
- **A plugin that does nothing** is what any plugin costs, because Traefik has to call it. It is too small to measure here, so the cost is in the code that the plugin runs.

Each number is the median of the rounds.

## How it is measured

<!-- results: environment -->

Measured on 2026-12-29 with Traefik 3.8.3 (Go 1.27.5), Docker on Windows, Intel(R) Core(TM) Ultra 7 265K, two processors for Traefik: 3 rounds, 1.5 seconds for each measurement.

<!-- end -->

- Traefik, the service (nginx) and the client ([oha](https://github.com/hatoo/oha)) run in containers of the same machine, each with its own two processors.
- Three Traefik are started, one for each way to run the plugin. Their logs confirm it. The compiled one is built from the source of the same version, like [traefik-with-plugins](https://github.com/david-garcia-garcia/traefik-with-plugins), with [this Dockerfile](../benchmarks/compiled/Dockerfile).
- Before measuring, every route is checked: its headers have to change as expected.
- Every round measures all the routes, in a random order.
- The access log of Traefik is off.

> [!NOTE]
> Your numbers will be different: they depend on the processor and on what else Traefik does. Compare the routes with each other, and measure in your own machine before you decide.

## Run it yourself

With Docker and Python, from the repository root. It takes about 10 minutes, and a few more the first time to compile Traefik, and it writes the results in this page:

```bash
python benchmarks/run.py
```

The routes, the rules and the measurement are in [`benchmarks/run.py`](../benchmarks/run.py), and every sample of this page in [`benchmarks/results.json`](../benchmarks/results.json).
