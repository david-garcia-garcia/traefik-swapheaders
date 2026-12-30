[README](../README.md) › [Documentation](README.md) › Benchmarks

# Benchmarks

What the plugin costs in a real Traefik, with real HTTP requests. It is measured in the three ways to run it: compiled in the binary of Traefik, and loaded by [Yaegi](https://github.com/traefik/yaegi), the interpreter of Go that Traefik uses for plugins, in its versions 2 and 1.

| | Compiled | Yaegi v2 | Yaegi v1, the default |
| --- | ---: | ---: | ---: |
| Processor time that one rule adds to a request | under 10 µs | 47 to 74 µs | 120 to 163 µs |
| Processor time of each rule after the first | about 1 µs | about 6 µs | about 27 µs |
| Requests that a busy Traefik serves, with one rule | more than 90% | about half | about a quarter |

- **Compile the plugin if Traefik has a lot of traffic.** The cost of one rule is then too small to measure here, like the one of the `headers` middleware of Traefik.
- **With Yaegi, prefer version 2.** It takes about half the time of version 1 with one rule, and less than a quarter with 50. It is still experimental in Traefik.
- **The client hardly notices it when Traefik is not busy**: with one rule and Yaegi v2, half of the responses take about 0.1 ms more.
- **It matters less when the service is slow.** The one of this test answers at once.

![Bar chart of the processor time that each configuration adds to a request: compiled, with Yaegi v2 and with Yaegi v1. The numbers are in the tables of this page.](../assets/benchmarks/cpu.svg)

## Compiled in Traefik

The plugin is part of the binary of Traefik, and no interpreter runs it. [traefik-with-plugins](https://github.com/david-garcia-garcia/traefik-with-plugins) publishes an image built in this way. With responses of 1 KB:

<!-- results: compiled 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 51 µs | – | 37,503 | 0.31 ms | 0.75 ms |
| `headers` middleware of Traefik, one response header | 49 µs | **-5.9 µs** (-7.7 to 7.1) | 40,062 | 0.32 ms | 0.97 ms |
| A plugin that does nothing | 46 µs | **-5.5 µs** (-11 to -2.8) | 42,008 | 0.31 ms | 0.81 ms |
| Set one request header | 50 µs | **-1.3 µs** (-6.2 to 2.6) | 37,845 | 0.32 ms | 0.96 ms |
| Set one response header | 53 µs | **4.3 µs** (-4.2 to 13) | 36,503 | 0.33 ms | 0.86 ms |
| Move a response header to the access log | 64 µs | **15 µs** (3.0 to 21) | 30,327 | 0.33 ms | 0.84 ms |
| Add an attribute to two cookies with a regular expression | 55 µs | **4.1 µs** (-3.7 to 14) | 35,077 | 0.38 ms | 1.24 ms |
| Set one response header, with two conditions | 53 µs | **4.8 µs** (-4.4 to 5.6) | 35,177 | 0.31 ms | 0.93 ms |
| Set 10 response headers | 61 µs | **12 µs** (3.9 to 16) | 30,949 | 0.32 ms | 0.88 ms |
| Set 50 response headers | 94 µs | **42 µs** (22 to 45) | 20,547 | 0.35 ms | 1.06 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: compiled 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 339 µs | – | 5,775 | 0.95 ms | 2.77 ms |
| A plugin that does nothing | 409 µs | **61 µs** (52 to 221) | 4,779 | 1.00 ms | 3.69 ms |
| Set one request header | 360 µs | **31 µs** (21 to 31) | 5,516 | 0.91 ms | 2.00 ms |
| Set one response header | 357 µs | **28 µs** (16 to 32) | 5,551 | 1.15 ms | 3.27 ms |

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
| No middleware | 65 µs | – | 30,009 | 0.33 ms | 0.87 ms |
| `headers` middleware of Traefik, one response header | 50 µs | **-15 µs** (-15 to -2.3) | 38,675 | 0.32 ms | 0.97 ms |
| A plugin that does nothing | 61 µs | **-4.8 µs** (-12 to 22) | 31,925 | 0.33 ms | 0.83 ms |
| Set one request header | 103 µs | **47 µs** (32 to 55) | 19,055 | 0.44 ms | 1.17 ms |
| Set one response header | 135 µs | **64 µs** (63 to 84) | 14,167 | 0.41 ms | 1.23 ms |
| Move a response header to the access log | 145 µs | **85 µs** (80 to 88) | 13,712 | 0.45 ms | 1.48 ms |
| Add an attribute to two cookies with a regular expression | 135 µs | **69 µs** (68 to 88) | 14,603 | 0.45 ms | 4.33 ms |
| Set one response header, with two conditions | 132 µs | **74 µs** (62 to 140) | 14,893 | 0.42 ms | 1.40 ms |
| Set 10 response headers | 173 µs | **111 µs** (108 to 121) | 11,353 | 0.45 ms | 2.52 ms |
| Set 50 response headers | 423 µs | **352 µs** (343 to 364) | 4,758 | 0.60 ms | 3.76 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v2 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 345 µs | – | 5,633 | 0.99 ms | 3.28 ms |
| A plugin that does nothing | 373 µs | **32 µs** (14 to 75) | 5,368 | 1.00 ms | 2.45 ms |
| Set one request header | 485 µs | **131 µs** (86 to 148) | 4,107 | 1.05 ms | 2.89 ms |
| Set one response header | 534 µs | **189 µs** (175 to 198) | 3,732 | 1.13 ms | 2.50 ms |

<!-- end -->

## Yaegi v1

The version that Traefik uses if you do not choose one. With responses of 1 KB:

<!-- results: yaegi-v1 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 50 µs | – | 38,655 | 0.31 ms | 0.86 ms |
| `headers` middleware of Traefik, one response header | 57 µs | **6.2 µs** (2.2 to 12) | 33,742 | 0.31 ms | 0.77 ms |
| A plugin that does nothing | 57 µs | **7.2 µs** (2.4 to 9.1) | 33,998 | 0.33 ms | 1.00 ms |
| Set one request header | 175 µs | **120 µs** (114 to 169) | 10,874 | 0.42 ms | 2.05 ms |
| Set one response header | 198 µs | **145 µs** (144 to 148) | 9,872 | 0.47 ms | 1.37 ms |
| Move a response header to the access log | 304 µs | **243 µs** (231 to 294) | 6,396 | 0.55 ms | 2.64 ms |
| Add an attribute to two cookies with a regular expression | 196 µs | **147 µs** (141 to 175) | 9,976 | 0.47 ms | 1.57 ms |
| Set one response header, with two conditions | 210 µs | **163 µs** (149 to 171) | 9,349 | 0.48 ms | 1.78 ms |
| Set 10 response headers | 465 µs | **416 µs** (397 to 423) | 4,297 | 0.64 ms | 5.51 ms |
| Set 50 response headers | 1,526 µs | **1,465 µs** (1,335 to 1,540) | 1,311 | 5.62 ms | 132.10 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v1 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 339 µs | – | 5,804 | 0.97 ms | 2.11 ms |
| A plugin that does nothing | 377 µs | **8.5 µs** (-42 to 61) | 5,096 | 0.88 ms | 2.64 ms |
| Set one request header | 488 µs | **137 µs** (82 to 155) | 4,060 | 1.23 ms | 5.16 ms |
| Set one response header | 749 µs | **347 µs** (330 to 415) | 2,661 | 1.33 ms | 8.47 ms |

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
