"""Measure what the plugin costs in a real Traefik, and write the results in the documentation.

One Traefik has the plugin compiled in it, and two load it, with Yaegi v2 and with Yaegi v1. Each scenario
is a route to the same service: without middlewares, with the headers middleware of
Traefik, or with the plugin. Every round measures all of them in a random order, so that
what else the machine does affects them alike.

Usage, with Docker running and nothing else busy in the machine:

    python benchmarks/run.py            # measure, about 10 minutes, and write the documentation
    python benchmarks/run.py --quick    # check that everything works; the numbers are not reliable
    python benchmarks/run.py --report   # write the documentation again from results.json

Set TRAEFIK_CPUS, SERVICE_CPUS and CLIENT_CPUS to choose the processors of each part.
"""

from __future__ import annotations

import json
import os
import platform
import random
import re
import subprocess
import sys
import time
from html import escape
from pathlib import Path
from statistics import median

HERE = Path(__file__).resolve().parent
DYNAMIC = HERE / "middlewares.yml"
RESULTS = HERE / "results.json"
PAGE = HERE.parent / "docs" / "benchmarks.md"
CHART = HERE.parent / "assets" / "benchmarks" / "cpu.svg"
CONNECTIONS = 50
NOISE = 10  # µs: the rounds differ by more than this, so the chart does not give smaller numbers
CLIENT = "ghcr.io/hatoo/oha:1.17.0"  # sends the requests
CLIENT_CPUS = os.environ.get("CLIENT_CPUS", "4,5")
# Container: its name in the chart, and what its log says only when it runs the plugin in that way
ENGINES = {
    "compiled": ("Compiled in Traefik", "Creating a compiled plugin"),
    "yaegi-v2": ("Yaegi v2", "Loading plugin with Yaegi v2"),
    "yaegi-v1": ("Yaegi v1 (default of Traefik)", None),
}
SMALL, LARGE = "1 KB", "1 MB"
FILES = {SMALL: ("small.html", 1 << 10), LARGE: ("large.html", 1 << 20)}
# Requests per second of the latency measurement: far below what Traefik can serve
RATES = {SMALL: 1000, LARGE: 200}


def set_header(target: str, header: str, value: str = "value") -> dict:
    return {"action": "set", "target": target, "header": header, "value": value}


def swapheaders(**lists: list) -> dict:
    return {"plugin": {"swapheaders": lists}}


PASSTHROUGH = {"plugin": {"passthrough": {}}}

# id, what the documentation calls it, body, middleware, a header of the response and its expected value.
# X-Received is the X-Added header that the service got.
SCENARIOS = [
    ("none", "No middleware", SMALL, None, "x-added", None),
    ("native", "`headers` middleware of Traefik, one response header", SMALL,
     {"headers": {"customResponseHeaders": {"X-Added": "value"}}}, "x-added", "value"),
    ("empty", "A plugin that does nothing", SMALL, PASSTHROUGH, "x-added", None),
    ("request", "Set one request header", SMALL,
     swapheaders(onRequest=[set_header("request", "X-Added")]), "x-received", "value"),
    ("response", "Set one response header", SMALL,
     swapheaders(onResponse=[set_header("response", "X-Added")]), "x-added", "value"),
    ("log", "Move a response header to the access log", SMALL,
     swapheaders(onRequest=[{"action": "delete", "target": "request", "header": "X-App-User"}],
                 onResponse=[{"action": "move", "from": "response", "to": "request", "header": "X-App-User"}]),
     "x-app-user", None),
    ("regex", "Add an attribute to two cookies with a regular expression", SMALL,
     swapheaders(onResponse=[{"action": "replace", "target": "response", "header": "Set-Cookie",
                              "pattern": "^([^;]+)(.*)$", "replacement": "$1; Secure$2"}]),
     "set-cookie", "session=0123456789abcdef; Secure; Path=/; HttpOnly"),
    ("when", "Set one response header, with two conditions", SMALL,
     swapheaders(onResponse=[set_header("response", "X-Added") | {"when": [
         {"from": "status", "pattern": "^200$"},
         {"from": "response", "header": "Content-Type", "pattern": "^text/html"}]}]), "x-added", "value"),
    ("rules-10", "Set 10 response headers", SMALL,
     swapheaders(onResponse=[set_header("response", f"X-Added-{n}") for n in range(10)]), "x-added-9", "value"),
    ("rules-50", "Set 50 response headers", SMALL,
     swapheaders(onResponse=[set_header("response", f"X-Added-{n}") for n in range(50)]), "x-added-49", "value"),
    ("large-none", "No middleware", LARGE, None, "x-added", None),
    ("large-empty", "A plugin that does nothing", LARGE, PASSTHROUGH, "x-added", None),
    ("large-request", "Set one request header", LARGE,
     swapheaders(onRequest=[set_header("request", "X-Added")]), "x-received", "value"),
    ("large-response", "Set one response header", LARGE,
     swapheaders(onResponse=[set_header("response", "X-Added")]), "x-added", "value"),
]


def docker(*args: str, env: dict | None = None) -> str:
    result = subprocess.run(["docker", *args], cwd=HERE, env=os.environ | (env or {}),
                            capture_output=True, text=True, encoding="utf-8")
    if result.returncode:
        sys.exit(f"docker {' '.join(args)}\n{result.stdout}{result.stderr}")
    return result.stdout + result.stderr if args[1] == "logs" else result.stdout


def compose(*args: str, env: dict | None = None) -> str:
    return docker("compose", *args, env=env)


def write_dynamic_configuration() -> None:
    """JSON is YAML too, so Traefik reads it."""
    routers, middlewares = {}, {}
    for name, _, body, middleware, _, _ in SCENARIOS:
        routers[name] = {"rule": f"PathPrefix(`/{name}/`)", "service": "service", "middlewares": ["strip"]}
        if middleware:
            middlewares[name] = middleware
            routers[name]["middlewares"].append(name)
    middlewares["strip"] = {"stripPrefix": {"prefixes": [f"/{name}/" for name, *_ in SCENARIOS]}}
    services = {"service": {"loadBalancer": {"servers": [{"url": "http://service"}]}}}
    DYNAMIC.write_text(json.dumps({"http": {"routers": routers, "middlewares": middlewares, "services": services}}, indent=1))


def url(engine: str, scenario: tuple) -> str:
    return f"http://{engine}/{scenario[0]}/{FILES[scenario[2]][0]}"


def start() -> None:
    write_dynamic_configuration()
    # The log of Traefik says how it runs the plugin, only with the DEBUG level, which would slow it down
    compose("up", "-d", "--build", env={"LOG_LEVEL": "DEBUG"})
    for name, size in FILES.values():
        compose("exec", "-T", "service", "sh", "-c", f"head -c {size} /dev/zero | tr '\\0' x > /usr/share/nginx/html/{name}")
    wait()
    for engine in ENGINES:
        log = compose("logs", engine)
        for other, (_, message) in ENGINES.items():
            if message and (message in log) != (other == engine):
                sys.exit(f"{engine} does not run the plugin as it should")
    compose("up", "-d")
    wait()
    for engine in ENGINES:
        for scenario in SCENARIOS:
            check(engine, scenario)
        if errors := compose("logs", engine).strip():
            sys.exit(errors)


def fetch(address: str) -> str:
    return compose("exec", "-T", "service", "sh", "-c", f"curl -s -m 5 -D - -o /dev/null {address} || true")


def wait() -> None:
    for engine in ENGINES:
        for _ in range(60):
            if " 200 " in fetch(url(engine, SCENARIOS[-1])).split("\n")[0]:
                break
            time.sleep(0.5)
        else:
            sys.exit(f"{engine} does not answer:\n{compose('logs', '--tail', '20', engine)}")


def check(engine: str, scenario: tuple) -> None:
    """A route that does nothing would give numbers that are too good."""
    response = fetch(url(engine, scenario))
    header, expected = scenario[4:]
    values = re.findall(rf"^{header}: (.*?)\r?$", response, re.M | re.I)
    if " 200 " not in response.split("\n")[0] or (values[:1] or [None])[0] != expected:
        sys.exit(f"{engine}, {scenario[0]}: expected {header}: {expected}\n{response}")


def cpu_seconds(engine: str) -> float:
    """Processor time that Traefik used since it started. Its process is number 1 of the container."""
    fields = docker("exec", f"swapheaders-benchmark-{engine}-1", "cat", "/proc/1/stat").rsplit(")", 1)[1].split()
    return (int(fields[11]) + int(fields[12])) / 100


def load(address: str, seconds: float, *options: str) -> dict:
    output = docker("run", "--rm", "--network", "swapheaders-benchmark_default", "--cpuset-cpus", CLIENT_CPUS, CLIENT, "--no-tui", "--output-format", "json",
                     "-z", f"{seconds}s", "-c", str(CONNECTIONS), *options, address)
    result = json.loads(output)
    codes = result["statusCodeDistribution"]
    # Requests in flight at the end are aborted, and are no errors of Traefik
    failed = {k: v for k, v in result["errorDistribution"].items() if "deadline" not in k}
    if set(codes) != {"200"} or failed:
        sys.exit(f"{address}: {codes} {failed}")
    return result | {"requests": codes["200"]}


def measure(engine: str, scenario: tuple, seconds: float) -> dict:
    address = url(engine, scenario)
    before = cpu_seconds(engine)
    full = load(address, seconds)
    used = cpu_seconds(engine) - before
    steady = load(address, seconds, "-q", str(RATES[scenario[2]]), "--latency-correction")
    return {
        "cpu_us": used / full["requests"] * 1e6,
        "cores": used / seconds,
        "rps": full["requests"] / seconds,
        "p50_us": steady["latencyPercentiles"]["p50"] * 1e6,
        "p99_us": steady["latencyPercentiles"]["p99"] * 1e6,
    }


def run(rounds: int, seconds: float) -> dict:
    start()
    cpu = compose("exec", "-T", "service", "sh", "-c", "grep -m1 'model name' /proc/cpuinfo || uname -m")
    traefik = compose("exec", "-T", "yaegi-v2", "traefik", "version")
    print("Every route does what it should. Measuring", flush=True)
    jobs = [(engine, scenario) for engine in ENGINES for scenario in SCENARIOS]
    samples: dict = {engine: {scenario[0]: [] for scenario in SCENARIOS} for engine in ENGINES}
    for engine in ENGINES:  # connections, caches and the size of the heap
        for scenario in SCENARIOS:
            load(url(engine, scenario), 0.5)
    for n in range(rounds):
        random.shuffle(jobs)
        for engine, scenario in jobs:
            samples[engine][scenario[0]].append(measure(engine, scenario, seconds))
        print(f"Round {n + 1} of {rounds}", flush=True)
        results = {
            "date": time.strftime("%Y-%m-%d"), "rounds": n + 1, "seconds": seconds,
            "cpu": cpu.split(":")[-1].strip(), "system": f"Docker on {platform.system()}",
            "traefik": re.search(r"Version:\s+(\S+)", traefik)[1], "go": re.search(r"Go version:\s+go(\S+)", traefik)[1],
            "samples": samples,
        }
        if rounds > 1:  # each round, so that a stopped measurement is not lost
            RESULTS.write_text(json.dumps(results, indent=1) + "\n", encoding="utf-8", newline="\n")
    return results


# Report


def values(results: dict, engine: str, name: str, field: str) -> list[float]:
    return [sample[field] for sample in results["samples"][engine][name]]


def added(results: dict, engine: str, scenario: tuple, field: str) -> list[float]:
    """The difference with no middleware, in each round."""
    base = "none" if scenario[2] == SMALL else "large-none"
    return [a - b for a, b in zip(values(results, engine, scenario[0], field), values(results, engine, base, field))]


def number(value: float) -> str:
    return f"{value:,.0f}" if abs(value) >= 9.95 else f"{value:.1f}"


def table(results: dict, body: str, engine: str) -> list[str]:
    lines = ["| Route | Processor time | Added by the middleware | Requests per second | Latency p50 | Latency p99 |",
             "| --- | ---: | ---: | ---: | ---: | ---: |"]
    for scenario in SCENARIOS:
        if scenario[2] != body:
            continue
        m = {f: median(values(results, engine, scenario[0], f)) for f in ("cpu_us", "rps", "p50_us", "p99_us")}
        extra = "–"
        if scenario[3]:
            a = added(results, engine, scenario, "cpu_us")
            extra = f"**{number(median(a))} µs** ({number(min(a))} to {number(max(a))})"
        lines.append(f"| {scenario[1]} | {number(m['cpu_us'])} µs | {extra} | {m['rps']:,.0f} "
                     f"| {m['p50_us'] / 1000:.2f} ms | {m['p99_us'] / 1000:.2f} ms |")
    return lines


def chart(results: dict) -> str:
    """Bars with the processor time that each configuration adds to a request, in each way to run the plugin."""
    rows = [s for s in SCENARIOS if s[2] == SMALL and s[3]]
    data = {(e, s[0]): max(0, median(added(results, e, s, "cpu_us"))) for e in ENGINES for s in rows}
    left, right, top, row = 400, 70, 84, 78
    width, height = 960, top + row * len(rows) + 40
    highest = max(data.values())
    step = next(s for s in (1, 2, 5, 10, 20, 50, 100, 200, 500, 1000, 2000) if highest / s <= 6)
    scale = (width - left - right) / highest
    out = [
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}" width="{width}" height="{height}" role="img" aria-labelledby="bt bd">',
        '<title id="bt">Processor time that each configuration adds to a request</title>',
        '<desc id="bd">Horizontal bars, in microseconds. The tables of the page have the same numbers.</desc>',
        "<style>text{font:14px system-ui,sans-serif;fill:#191919}.m{fill:#666}.g{stroke:#e2e2e2}.b{fill:#fff}.v2{fill:#257de0}.v1{fill:#f47230}.co{fill:#00b894}"
        "@media(prefers-color-scheme:dark){text{fill:#efefef}.m{fill:#9c9c9c}.g{stroke:#383838}.b{fill:#191919}.v2{fill:#338ced}.v1{fill:#e76624}.co{fill:#00a888}}</style>",
        f'<rect class="b" width="{width}" height="{height}" rx="8"/>',
        '<text x="24" y="32" style="font-size:16px;font-weight:600">Processor time added to each request, in µs (less is better)</text>',
    ]
    series = {"compiled": ("co", 24), "yaegi-v2": ("v2", 200), "yaegi-v1": ("v1", 300)}
    for engine, (css, x) in series.items():
        out.append(f'<rect class="{css}" x="{x}" y="49" width="12" height="12" rx="3"/><text x="{x + 18}" y="60">{ENGINES[engine][0]}</text>')
    bottom = top + row * len(rows)
    for tick in range(0, int(highest) + 1, step):
        x = left + tick * scale
        out.append(f'<line class="g" x1="{x:.1f}" x2="{x:.1f}" y1="{top}" y2="{bottom}"/>'
                   f'<text class="m" x="{x:.1f}" y="{bottom + 22}" text-anchor="middle" style="font-size:12px">{tick:,}</text>')
    for n, scenario in enumerate(rows):
        y = top + n * row + 10
        label = escape(scenario[1].replace("`", "").replace("Add an attribute to two cookies with a regular expression", "Change two cookies with a regular expression"))
        label = label.replace("headers middleware of Traefik, one response header", "headers middleware of Traefik, one header")
        out.append(f'<text x="{left - 14}" y="{y + 34}" text-anchor="end">{label}</text>')
        for offset, (engine, (css, _)) in enumerate(series.items()):
            value = data[engine, scenario[0]]
            w = max(value * scale, 1)
            r = min(4, w)
            y1 = y + offset * 20
            out.append(f'<path class="{css}" d="M{left} {y1}h{w - r:.1f}q{r} 0 {r} {r}v{18 - 2 * r}q0 {r} -{r} {r}h-{w - r:.1f}z">'
                       f"<title>{label}, {ENGINES[engine][0]}: {number(value)} µs</title></path>"
                       f'<text x="{left + w + 8:.1f}" y="{y1 + 14}" style="font-size:13px">{number(value) if value >= NOISE else f"under {NOISE}"}</text>')
    return "\n".join([*out, "</svg>", ""])


def report(results: dict) -> None:
    CHART.parent.mkdir(parents=True, exist_ok=True)
    CHART.write_text(chart(results), encoding="utf-8", newline="\n")
    blocks = {f"{engine} {body}": table(results, body, engine) for engine in ENGINES for body in (SMALL, LARGE)}
    blocks["environment"] = [
        f"Measured on {results['date']} with Traefik {results['traefik']} (Go {results['go']}), {results['system']}, "
        f"{results['cpu']}, two processors for Traefik: {results['rounds']} rounds, {results['seconds']:g} seconds for each measurement."]
    text = PAGE.read_text(encoding="utf-8")
    for name, lines in blocks.items():
        text, count = re.subn(rf"(<!-- results: {re.escape(name)} -->\n).*?(\n<!-- end -->)",
                              lambda m: m[1] + "\n" + "\n".join(lines) + "\n" + m[2], text, flags=re.S)
        if count != 1:
            sys.exit(f"{PAGE} has no place for the results of {name}")
    PAGE.write_text(text, encoding="utf-8", newline="\n")


def main() -> None:
    options = sys.argv[1:]
    if options == ["--report"]:
        report(json.loads(RESULTS.read_text(encoding="utf-8")))
        return
    if options not in ([], ["--quick"]):
        sys.exit(__doc__)
    try:
        results = run(*((1, 1) if options else (3, 1.5)))
    finally:
        compose("down", "-v")
        DYNAMIC.unlink(missing_ok=True)
    if options:
        for engine in ENGINES:
            print(engine, *table(results, SMALL, engine), *table(results, LARGE, engine), sep="\n")
        return
    report(results)


if __name__ == "__main__":
    main()
