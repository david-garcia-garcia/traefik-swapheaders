[README](../README.md) › [Documentation](README.md) › Benchmarks

# Benchmarks

What the plugin costs in a real Traefik, with real HTTP requests. Traefik loads it as in any installation, and Yaegi, its interpreter of Go, runs it.

- **One rule adds 0.04 to 0.06 ms of processor time to a request with Yaegi v2**, and 0.09 to 0.12 ms with Yaegi v1, the default of Traefik.
- **Each rule after the first adds about 6 µs with Yaegi v2**, and about 25 µs with Yaegi v1.
- **The client hardly notices it when Traefik is not busy**: with one rule and Yaegi v2, half of the responses take about 0.1 ms more.
- **A busy Traefik serves fewer requests**: about half with one rule and Yaegi v2, and about a third with Yaegi v1. This is the case of a service that answers at once; the same time matters less when the service is slow.
- The `headers` middleware of Traefik is compiled and its cost is too small to measure here. If it can do what you need, use it.

![Bar chart of the processor time that each configuration adds to a request, with Yaegi v2 and Yaegi v1. The numbers are in the tables of this page.](../assets/benchmarks/cpu.svg)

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
| No middleware | 51 µs | – | 38,461 | 0.31 ms | 0.78 ms |
| `headers` middleware of Traefik, one response header | 55 µs | **6.3 µs** (-18 to 17) | 35,398 | 0.30 ms | 0.77 ms |
| A plugin that does nothing | 57 µs | **5.7 µs** (-5.8 to 21) | 33,186 | 0.32 ms | 0.85 ms |
| Set one request header | 95 µs | **39 µs** (30 to 52) | 20,048 | 0.39 ms | 2.47 ms |
| Set one response header | 114 µs | **60 µs** (45 to 68) | 16,753 | 0.42 ms | 1.14 ms |
| Move a response header to the access log | 138 µs | **90 µs** (55 to 115) | 14,201 | 0.42 ms | 1.03 ms |
| Add an attribute to two cookies with a regular expression | 114 µs | **64 µs** (56 to 90) | 16,819 | 0.40 ms | 1.27 ms |
| Set one response header, with two conditions | 112 µs | **60 µs** (55 to 83) | 17,581 | 0.40 ms | 1.21 ms |
| Set 10 response headers | 162 µs | **110 µs** (96 to 125) | 12,247 | 0.44 ms | 1.35 ms |
| Set 50 response headers | 396 µs | **347 µs** (320 to 378) | 4,868 | 0.60 ms | 4.89 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v2 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 343 µs | – | 5,818 | 0.94 ms | 1.65 ms |
| A plugin that does nothing | 359 µs | **14 µs** (-33 to 92) | 5,569 | 0.97 ms | 1.95 ms |
| Set one request header | 422 µs | **89 µs** (48 to 201) | 4,629 | 1.15 ms | 6.02 ms |
| Set one response header | 494 µs | **169 µs** (120 to 194) | 3,901 | 1.16 ms | 2.25 ms |

<!-- end -->

## Yaegi v1

The version that Traefik uses if you do not choose one. With responses of 1 KB:

<!-- results: yaegi-v1 1 KB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 50 µs | – | 38,165 | 0.31 ms | 0.87 ms |
| `headers` middleware of Traefik, one response header | 48 µs | **-2.1 µs** (-9.0 to 4.6) | 40,357 | 0.30 ms | 0.79 ms |
| A plugin that does nothing | 52 µs | **0.9 µs** (-6.9 to 8.2) | 36,609 | 0.31 ms | 0.96 ms |
| Set one request header | 141 µs | **92 µs** (83 to 96) | 13,785 | 0.41 ms | 1.26 ms |
| Set one response header | 169 µs | **119 µs** (105 to 136) | 11,452 | 0.43 ms | 1.36 ms |
| Move a response header to the access log | 219 µs | **169 µs** (163 to 202) | 8,767 | 0.46 ms | 1.40 ms |
| Add an attribute to two cookies with a regular expression | 181 µs | **131 µs** (112 to 161) | 10,778 | 0.44 ms | 1.73 ms |
| Set one response header, with two conditions | 183 µs | **129 µs** (127 to 136) | 10,797 | 0.45 ms | 2.03 ms |
| Set 10 response headers | 389 µs | **339 µs** (332 to 387) | 5,039 | 0.60 ms | 5.13 ms |
| Set 50 response headers | 1,411 µs | **1,359 µs** (1,322 to 1,373) | 1,431 | 2.10 ms | 12.92 ms |

<!-- end -->

With responses of 1 MB:

<!-- results: yaegi-v1 1 MB -->

| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| No middleware | 348 µs | – | 5,689 | 0.92 ms | 1.76 ms |
| A plugin that does nothing | 380 µs | **3.6 µs** (-34 to 58) | 5,232 | 0.94 ms | 1.88 ms |
| Set one request header | 466 µs | **101 µs** (6.1 to 145) | 4,129 | 1.31 ms | 4.96 ms |
| Set one response header | 683 µs | **308 µs** (216 to 441) | 2,901 | 1.28 ms | 4.90 ms |

<!-- end -->

## How to read the tables

- **Processor time** is what the whole Traefik process uses for each request, with as many requests as it can serve. It is the most reliable number to compare, and the one that decides how many processors you need.
- **Added by the middleware** is the difference with the route without middlewares. Between brackets, the lowest and the highest of all the rounds. With 1 KB, differences of less than about 20 µs are noise, and that is why some are negative. With 1 MB the noise is larger.
- **Requests per second** is the most that Traefik serves with two processors and 50 connections.
- **Latency** is what the client waits when Traefik is not busy: 1,000 requests per second with 1 KB, and 200 with 1 MB. It includes the network and the service. With 50 rules and Yaegi v1, that is already 70% of what Traefik can serve.
- **A plugin that does nothing** is what any plugin costs, because Traefik has to call the interpreter. It is too small to measure here, so the cost is in the code that the plugin runs.

Each number is the median of the rounds.

## How it is measured

<!-- results: environment -->

Measured on 2026-12-29 with Traefik 3.8.3 (Go 1.27.5), Docker on Windows, Intel(R) Core(TM) Ultra 7 265K, two processors for Traefik: 5 rounds, 1.5 seconds for each measurement.

<!-- end -->

- Traefik, the service (nginx) and the client ([oha](https://github.com/hatoo/oha)) run in containers of the same machine, each with its own two processors.
- Two Traefik are started, one with each version of Yaegi. The log of Traefik confirms which one it uses.
- Before measuring, every route is checked: its headers have to change as expected.
- Every round measures all the routes, in a random order.
- The access log of Traefik is off.

> [!NOTE]
> Your numbers will be different: they depend on the processor and on what else Traefik does. Compare the routes with each other, and measure in your own machine before you decide.

## Run it yourself

With Docker and Python, from the repository root. It takes about 7 minutes, and it writes the results in this page:

```bash
python benchmarks/run.py
```

The routes, the rules and the measurement are in [`benchmarks/run.py`](../benchmarks/run.py), and every sample of this page in [`benchmarks/results.json`](../benchmarks/results.json).
