"""Draw the animated diagrams of the documentation as SVG files.

GitHub shows an SVG as an image, and its CSS animation plays there. The site
puts the same SVG in the page and adds a button per scene (javascripts/diagram.js).

Usage (from the repository root), after changing this file:

    python docs-site/diagrams.py

The site build fails when an SVG does not match this file.
"""

from __future__ import annotations

import json
import re
import textwrap
from collections.abc import Callable
from dataclasses import dataclass, field
from html import escape
from math import dist
from pathlib import Path

FOLDER = Path(__file__).resolve().parent.parent / "assets" / "diagrams"
SPEED = 430  # pixels per second
TRAIL = 60
FADE = 0.2

LIGHT = {
    "bg": "#f8fafc", "frame": "#ffffff", "border": "#cbd5e1", "node": "#ffffff", "text": "#0f172a", "muted": "#56637a",
    "edge": "#94a3b8", "on": "#ffffff", "main": "#4338ca", "plugin": "#eef2ff", "log-bg": "#fff7e6",
    "ok": "#15803d", "bad": "#c62828", "log": "#b45309", "info": "#2563eb",
}
DARK = {
    "bg": "#111a22", "frame": "#17232d", "border": "#334656", "node": "#1f2e3a", "text": "#e6f1f5", "muted": "#a3b4c2",
    "edge": "#678093", "on": "#0c141a", "main": "#a5b4fc", "plugin": "#1e1f45", "log-bg": "#33291a",
    "ok": "#4ade80", "bad": "#f87171", "log": "#fbbf24", "info": "#93c5fd",
}


@dataclass
class Drawing:
    """What one SVG shows. """

    name: str
    key: str  # prefix of the ids and classes, so that two drawings can share a page
    size: tuple[int, int]
    title: str
    still: str  # caption when the reader asked for no motion
    frames: dict  # boxes around other boxes: x, y, width, height, title
    nodes: dict  # x, y, width, height, name, second line, kind
    edges: dict  # points, kind (request, call, log), arrow at both ends
    labels: list  # x, y, anchor, kind, text
    scenes: Callable[[Film], None]
    wrap: int = 100  # characters in a line of the caption
    static: list[str] = field(default_factory=list)  # more elements, over the frames
    css: list[str] = field(default_factory=list)  # the rules those elements need

    @property
    def target(self) -> Path:
        return FOLDER / f"{self.name}.svg"

    def center(self, node: str) -> tuple[float, float]:
        x, y, w, h = self.nodes[node][:4]
        return x + w / 2, y + h / 2


def rounded(points: list, radius: float = 12) -> str:
    """The path of a polyline with rounded corners."""
    out = f"M{points[0][0]:g} {points[0][1]:g}"
    for a, corner, b in zip(points, points[1:], points[2:]):
        enter, leave = (tuple(c + (p - c) * radius / dist(q, corner) for p, c in zip(q, corner)) for q in (a, b))
        out += f"L{enter[0]:g} {enter[1]:g}Q{corner[0]:g} {corner[1]:g} {leave[0]:g} {leave[1]:g}"
    return out + f"L{points[-1][0]:g} {points[-1][1]:g}"

class Film:
    """Collects keyframes and the elements they move, on one time line."""

    def __init__(self, drawing: Drawing) -> None:
        self.drawing = drawing
        self.keyframes: list[tuple[str, list]] = []
        self.scenes: list[dict] = []
        self.under: list[str] = []
        self.over: list[str] = []
        self.top: list[str] = []
        self.now = 0.0

    def animate(self, frames: list) -> str:
        name = f"arch-{len(self.keyframes)}"
        self.keyframes.append((name, frames))
        return f"arch-anim {name}"

    def show(self, start: float, stop: float) -> str:
        return self.animate([
            (start, {"opacity": 0}), (start + FADE, {"opacity": 1}), (stop - FADE, {"opacity": 1}), (stop, {"opacity": 0}),
        ])

    def travel(self, points: list, color: str, start: float) -> float:
        """Send a dot with a trail along the points; return when it arrives."""
        marks = [0.0]
        for a, b in zip(points, points[1:]):
            marks.append(marks[-1] + dist(a, b))
        total = marks[-1]
        duration = max(total / SPEED, 0.35)
        stop = start + duration
        trail = min(TRAIL, total / 2)
        gone = stop + duration * trail / total
        dot = self.animate(
            [(start - 0.01, {"opacity": 0}), (start, {"opacity": 1}), (stop, {"opacity": 1}), (stop + 0.01, {"opacity": 0})]
            + [(start + duration * m / total, {"transform": f"translate({p[0]:g}px,{p[1]:g}px)"}) for p, m in zip(points, marks)]
        )
        tail = self.animate([
            (start - 0.01, {"opacity": 0}), (start, {"opacity": 0.5, "stroke-dashoffset": f"{trail:.0f}"}),
            (gone, {"opacity": 0.5, "stroke-dashoffset": f"{-total:.0f}"}), (gone + 0.01, {"opacity": 0}),
        ])
        self.under.append(
            f'<path class="arch-trail arch-{color} {tail}" d="{rounded(points)}" pathLength="{total:.0f}" '
            f'stroke-dasharray="{trail:.0f} {2 * total:.0f}"/>'
        )
        self.over.append(f'<circle class="arch-dot arch-{color} {dot}" r="6.5"/>')
        return stop

    def glow(self, node: str, color: str, start: float, stop: float) -> None:
        x, y, w, h = self.drawing.nodes[node][:4]
        self.over.append(
            f'<rect class="arch-glow arch-{color} {self.show(start, stop)}" x="{x}" y="{y}" width="{w}" height="{h}" rx="10"/>'
        )

    def badge(self, node: str, color: str, text: str, start: float, stop: float) -> None:
        """A label on the top edge of a node, such as the status the visitor gets."""
        w = 18 + 8 * len(text)
        x, y = self.drawing.center(node)[0], self.drawing.nodes[node][1]
        self.top.append(
            f'<g class="{self.show(start, stop)}"><rect class="arch-dot arch-{color}" x="{x - w / 2:g}" y="{y - 20}" width="{w}" height="24" rx="12"/>'
            f'<text class="arch-badge" x="{x:g}" y="{y - 3}">{escape(text)}</text></g>'
        )

class Scene:
    """One scene: every mark it leaves stays until the scene ends."""

    def __init__(self, film: Film, label: str, caption: str) -> None:
        self.film, self.label, self.caption = film, label, caption
        self.start, self.at = film.now, film.now + 0.5
        self.marks: list = []

    def __enter__(self) -> "Scene":
        return self

    def __exit__(self, *_: object) -> None:
        # Long enough to read the caption.
        stop = max(self.at + 1.6, self.start + 1.5 + len(self.caption) / 21)
        for n, (call, args, start) in enumerate(self.marks):
            # A new mark on a node replaces the one it had.
            following = [m[2] for m in self.marks[n + 1 :] if m[0] == call and m[1][0] == args[0]]
            call(*args, start, following[0] + FADE if following else stop)
        self.film.over.append(caption(self.film.drawing, self.caption, self.film.show(self.start, stop)))
        self.film.scenes.append({"label": self.label, "at": round(self.start, 2), "caption": self.caption})
        self.film.now = stop

    def glow(self, node: str, color: str) -> None:
        if any(m[0] == self.film.glow and m[1] == (node, color) for m in self.marks):
            return
        self.marks.append((self.film.glow, (node, color), self.at - 0.05))

    def badge(self, node: str, color: str, text: str) -> None:
        self.marks.append((self.film.badge, (node, color, text), self.at - 0.05))

    def go(self, edge: str, color: str, back: bool = False) -> None:
        points = self.film.drawing.edges[edge][0]
        self.at = self.film.travel(points[::-1] if back else points, color, self.at)


def caption(drawing: Drawing, text: str, cls: str) -> str:
    width, height = drawing.size
    limit = drawing.wrap
    rows = textwrap.wrap(text, limit)
    while len(textwrap.wrap(text, limit - 1)) == len(rows):  # Lines of a similar length.
        limit -= 1
    rows = textwrap.wrap(text, limit)
    spans = "".join(f'<tspan x="{width / 2:g}" y="{height - 45 + 22 * n}">{escape(row)}</tspan>' for n, row in enumerate(rows))
    return f'<text class="arch-caption {cls}">{spans}</text>'

def style(film: Film) -> str:
    def palette(colors: dict) -> str:
        return ";".join(f"--a-{name}:{value}" for name, value in colors.items())

    rules = [
        f".arch{{{palette(LIGHT)};font-family:Inter,system-ui,-apple-system,'Segoe UI',sans-serif}}",
        f"@media (prefers-color-scheme:dark){{.arch{{{palette(DARK)}}}}}",
        # On the site the reader picks the scheme.
        f"[data-md-color-scheme=default] .arch{{{palette(LIGHT)}}}",
        f"[data-md-color-scheme=slate] .arch{{{palette(DARK)}}}",
        ".arch-bg{fill:var(--a-bg);stroke:var(--a-border)}",
        ".arch-frame{fill:var(--a-frame);stroke:var(--a-border);stroke-width:1.5}",
        ".arch-frame.arch-plugin{fill:var(--a-plugin);stroke:var(--a-main);stroke-width:2}",
        ".arch-title{fill:var(--a-muted);font-size:13px;font-weight:600}.arch-title.arch-plugin{fill:var(--a-main)}",
        ".arch-node{fill:var(--a-node);stroke:var(--a-edge);stroke-width:1.5}",
        ".arch-node.arch-log{fill:var(--a-log-bg);stroke:var(--a-log);stroke-width:2}",
        ".arch-name{fill:var(--a-text);font-size:14.5px;font-weight:600;text-anchor:middle}",
        ".arch-sub{fill:var(--a-muted);font-size:12px;text-anchor:middle}",
        ".arch-edge{fill:none;stroke:var(--a-edge);stroke-width:1.8}",
        ".arch-edge.arch-call{stroke-dasharray:5 4}",
        ".arch-edge.arch-log{stroke:var(--a-log);stroke-width:2.4;stroke-dasharray:1 6;stroke-linecap:round}",
        ".arch-label{fill:var(--a-muted);font-size:12.5px}",
        ".arch-label.arch-log{fill:var(--a-log);font-weight:600}",
        ".arch-head-edge{fill:var(--a-edge)}.arch-head-log{fill:var(--a-log)}",
        ".arch-badge{fill:var(--a-on);font-size:13px;font-weight:700;text-anchor:middle}",
        ".arch-caption{fill:var(--a-text);font-size:17px;font-weight:600;text-anchor:middle}",
        ".arch-glow{fill-opacity:.13;stroke-width:3}.arch-trail{fill:none;stroke-width:6;stroke-linecap:round}",
    ]
    for color in ("ok", "bad", "log", "info"):
        rules.append(
            f".arch-glow.arch-{color},.arch-dot.arch-{color}{{fill:var(--a-{color})}}"
            f".arch-glow.arch-{color},.arch-trail.arch-{color}{{stroke:var(--a-{color})}}"
        )
    rules += [
        f".arch-anim{{opacity:0;animation:{film.now:.2f}s linear infinite}}.arch-still{{opacity:0}}",
        "@media (prefers-reduced-motion:reduce){.arch .arch-anim{animation:none}.arch-still{opacity:1}}",
    ]
    rules += film.drawing.css
    for name, frames in film.keyframes:
        merged: dict[float, dict] = {0: {"opacity": 0}}
        for time, properties in frames:
            merged.setdefault(round(100 * max(time, 0) / film.now, 3), {}).update(properties)
        body = "".join(f"{at:g}%{{{';'.join(f'{k}:{v}' for k, v in merged[at].items())}}}" for at in sorted(merged))
        rules.append(f".arch .{name}{{animation-name:{name}}}@keyframes {name}{{{body}100%{{opacity:0}}}}")
    return "\n".join(rules)

def draw(drawing: Drawing) -> str:
    film = Film(drawing)
    drawing.scenes(film)
    width, height = drawing.size
    frames, edges, nodes = [], [], []
    for name, (x, y, w, h, title) in drawing.frames.items():
        extra = " arch-plugin" if name.startswith("plugin") else ""
        frames.append(f'<rect class="arch-frame{extra}" x="{x}" y="{y}" width="{w}" height="{h}" rx="14"/>')
        frames.append(f'<text class="arch-title{extra}" x="{x + 16}" y="{y + 22}">{title}</text>')
    for points, kind, both in drawing.edges.values():
        head = "log" if kind == "log" else "edge"
        start = f' marker-start="url(#arch-{head})"' if both else ""
        edges.append(f'<path class="arch-edge arch-{kind}" d="{rounded(points)}"{start} marker-end="url(#arch-{head})"/>')
    for x, y, anchor, kind, text in drawing.labels:
        extra = f" arch-{kind}" if kind else ""
        edges.append(f'<text class="arch-label{extra}" x="{x}" y="{y}" text-anchor="{anchor}">{text}</text>')
    for x, y, w, h, name, sub, kind in drawing.nodes.values():
        extra = " arch-log" if kind == "log" else ""
        nodes.append(f'<rect class="arch-node{extra}" x="{x}" y="{y}" width="{w}" height="{h}" rx="10"/>')
        nodes.append(f'<text class="arch-name" x="{x + w / 2:g}" y="{y + h / 2 - 3:g}">{name}</text>')
        nodes.append(f'<text class="arch-sub" x="{x + w / 2:g}" y="{y + h / 2 + 14:g}">{sub}</text>')
    markers = "".join(
        f'<marker id="arch-{head}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" '
        f'orient="auto-start-reverse"><path class="arch-head-{head}" d="M0 0L10 5L0 10z"/></marker>'
        for head in ("edge", "log")
    )
    data = escape(json.dumps(film.scenes, ensure_ascii=False, separators=(",", ":")))
    svg = "\n".join([
        f'<svg class="arch" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}" width="{width}" height="{height}" role="img" aria-labelledby="arch-t arch-d" data-scenes="{data}">',
        f'<title id="arch-t">{drawing.title}</title>',
        f'<desc id="arch-d">{escape(" ".join(scene["caption"] for scene in film.scenes))}</desc>',
        f"<style>\n{style(film)}\n</style>",
        f"<defs>{markers}</defs>",
        f'<rect class="arch-bg" x="0.5" y="0.5" width="{width - 1}" height="{height - 1}" rx="14"/>',
        *frames, *edges, *drawing.static, *film.under, *nodes, *film.over, *film.top, caption(drawing, drawing.still, "arch-still"),
        "</svg>",
    ]) + "\n"
    return re.sub(r"\barch\b", drawing.key, svg)

def request_scenes(film: Film) -> None:
    with Scene(film, "Change the request", "An onRequest rule adds a header before the service is called. The service gets it, and so does the access log.") as s:
        s.go("enter", "info")
        s.glow("on-request", "ok")
        s.badge("on-request", "ok", "set X-Environment")
        s.at += 0.4
        s.go("call", "ok")
        s.glow("service", "ok")
        s.badge("service", "ok", "X-Environment")
        s.go("log", "log")
        s.glow("log", "log")
        s.badge("log", "log", "X-Environment")

    with Scene(film, "Change the response", "An onResponse rule deletes a header of the response before it leaves Traefik. The client never sees it.") as s:
        s.glow("service", "info")
        s.badge("service", "info", "Server: nginx")
        s.go("answer", "info")
        s.glow("on-response", "bad")
        s.badge("on-response", "bad", "delete Server")
        s.at += 0.4
        s.go("leave", "ok")
        s.glow("client", "ok")
        s.badge("client", "ok", "no Server")

    with Scene(film, "Log and hide", "The service says who the user is in a response header. An onResponse rule moves it to the request: it is logged, and the client does not get it.") as s:
        s.glow("service", "info")
        s.badge("service", "info", "X-App-User: 42")
        s.go("answer", "info")
        s.glow("on-response", "log")
        s.badge("on-response", "log", "move to request")
        s.at += 0.4
        s.go("log", "log")
        s.glow("log", "log")
        s.badge("log", "log", "X-App-User: 42")
        s.go("leave", "ok")
        s.glow("client", "ok")
        s.badge("client", "ok", "no X-App-User")

    with Scene(film, "Give it back", "The request ID is deleted, so the service does not get it. The response rules still find it in originalRequest and return it to the client.") as s:
        s.badge("client", "info", "X-Request-Id")
        s.go("enter", "info")
        s.glow("on-request", "bad")
        s.badge("on-request", "bad", "delete X-Request-Id")
        s.at += 0.4
        s.go("call", "ok")
        s.glow("service", "ok")
        s.go("answer", "ok")
        s.go("original", "info")
        s.glow("on-response", "info")
        s.badge("on-response", "info", "copy original")
        s.at += 0.4
        s.go("leave", "info")
        s.glow("client", "ok")
        s.badge("client", "ok", "X-Request-Id")


REQUEST = Drawing(
    name="request",
    key="req",
    size=(1120, 544),
    title="Where the rules run",
    still="onRequest rules run before the service is called, and onResponse rules before the client gets the response.",
    frames={
        "traefik": (215, 40, 680, 292, "Traefik"),
        "plugin": (375, 74, 360, 242, "This plugin"),
    },
    nodes={
        "client": (20, 128, 140, 168, "Client", "browser, API or bot", ""),
        "on-request": (430, 122, 250, 52, "onRequest", "rules, in order", ""),
        "on-response": (430, 248, 250, 52, "onResponse", "rules, in order", ""),
        "service": (960, 128, 140, 168, "Service", "your application", ""),
        "log": (455, 400, 200, 56, "access.log", "request headers", "log"),
    },
    edges={
        "enter": ([(160, 148), (430, 148)], "request", False),
        "call": ([(680, 148), (960, 148)], "request", False),
        "answer": ([(960, 274), (680, 274)], "request", False),
        "leave": ([(430, 274), (160, 274)], "request", False),
        "original": ([(650, 174), (650, 248)], "call", False),
        "log": ([(555, 300), (555, 400)], "log", False),
    },
    labels=[
        (230, 138, "start", "", "request"),
        (290, 294, "end", "", "response"),
        (642, 203, "end", "", "originalRequest"),
        (565, 370, "start", "log", "writes at the end"),
    ],
    scenes=request_scenes,
)


def order_scenes(film: Film) -> None:
    with Scene(film, "Request", "The request goes through the list in its order. The rules see what the first middleware added, and not what the last one will add.") as s:
        s.go("enter", "info")
        s.glow("before", "info")
        s.badge("before", "info", "adds X-Auth-User")
        s.at += 0.4
        s.go("one", "info")
        s.glow("plugin", "ok")
        s.badge("plugin", "ok", "sees X-Auth-User")
        s.at += 0.4
        s.go("two", "info")
        s.glow("after", "bad")
        s.badge("after", "bad", "added too late")
        s.at += 0.4
        s.go("call", "info")
        s.glow("service", "info")

    with Scene(film, "Response", "The response comes back in the opposite order. The rules can change what the last middleware added, and not what the first one will add.") as s:
        s.glow("service", "info")
        s.go("answer", "info")
        s.glow("after", "info")
        s.badge("after", "info", "adds X-Frame-Options")
        s.at += 0.4
        s.go("back-two", "info")
        s.glow("plugin", "ok")
        s.badge("plugin", "ok", "can change it")
        s.at += 0.4
        s.go("back-one", "info")
        s.glow("before", "bad")
        s.badge("before", "bad", "added too late")
        s.at += 0.4
        s.go("leave", "info")
        s.glow("client", "info")


ORDER = Drawing(
    name="order",
    key="ord",
    size=(1120, 340),
    title="What the rules see, depending on the order of the middlewares",
    still="Rules see the request headers of the middlewares before the plugin, and the response headers of the ones after it.",
    frames={
        "traefik": (195, 40, 730, 200, "middlewares: [first, my-headers, last]"),
    },
    nodes={
        "client": (20, 110, 120, 100, "Client", "", ""),
        "before": (225, 110, 180, 100, "first", "another middleware", ""),
        "plugin": (470, 110, 180, 100, "my-headers", "this plugin", ""),
        "after": (715, 110, 180, 100, "last", "another middleware", ""),
        "service": (980, 110, 120, 100, "Service", "", ""),
    },
    edges={
        "enter": ([(140, 135), (225, 135)], "request", False),
        "one": ([(405, 135), (470, 135)], "request", False),
        "two": ([(650, 135), (715, 135)], "request", False),
        "call": ([(895, 135), (980, 135)], "request", False),
        "answer": ([(980, 185), (895, 185)], "request", False),
        "back-two": ([(715, 185), (650, 185)], "request", False),
        "back-one": ([(470, 185), (405, 185)], "request", False),
        "leave": ([(225, 185), (140, 185)], "request", False),
    },
    labels=[],
    scenes=order_scenes,
)

DRAWINGS = [REQUEST, ORDER]


def outdated() -> list[str]:
    """The SVG files that are missing or do not match this script."""
    return [d.target.name for d in DRAWINGS if not d.target.exists() or d.target.read_text(encoding="utf-8") != draw(d)]


if __name__ == "__main__":
    FOLDER.mkdir(parents=True, exist_ok=True)
    for drawing in DRAWINGS:
        drawing.target.write_text(draw(drawing), encoding="utf-8", newline="\n")
        print(drawing.target.name)
