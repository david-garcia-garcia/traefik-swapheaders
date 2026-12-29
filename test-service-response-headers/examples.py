"""Turns the examples of the documentation into a Traefik configuration.

Every `yaml` block of docs/examples-*.md that defines middlewares gets a route on
/examples/<first middleware>, with all the middlewares of the block in the written order.
"""
from pathlib import Path
import re

BLOCK_RE = re.compile(r"^```yaml\nhttp:\n  middlewares:\n(.*?)^```$", re.M | re.S)
NAME_RE = re.compile(r"^    ([\w-]+):", re.M)


def configuration(folder):
    routers, middlewares, seen = [], [], set()
    for page in sorted(Path(folder).glob("examples-*.md")):
        for block in BLOCK_RE.findall(page.read_text(encoding="utf-8").replace("\r\n", "\n")):
            names = NAME_RE.findall(block)
            if seen.intersection(names):
                raise ValueError(f"{page.name}: repeated middleware in {names}")
            seen.update(names)
            middlewares.append(block)
            routers.append(
                f"    {names[0]}:\n"
                f"      rule: Path(`/examples/{names[0]}`)\n"
                f"      entryPoints: [web]\n"
                f"      middlewares: [{', '.join(names)}]\n"
                f"      service: echo@file\n"
            )
    return "http:\n  routers:\n" + "".join(routers) + "  middlewares:\n" + "".join(middlewares)
