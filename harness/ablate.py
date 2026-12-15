#!/usr/bin/env python3
"""Produce a task's degraded docs condition by mechanically removing real content from the synced
full docs -- never by narrating or rewriting. Every removal is declared in the task's
ablation.json and is either a whole section (by heading text) or an exact literal substring; if a
declared substring doesn't appear in the synced docs (exactly once), this fails loudly rather than
silently drifting out of sync with upstream doc changes.

Output goes to products/<product>/tasks/<task>/docs/degraded/ (task-specific), not
products/<product>/docs/degraded/ (product-level) -- different tasks in the same product ablate
different things from the same shared full/ docs, so a product-level degraded/ would get silently
overwritten by whichever task's ablate.py ran most recently.

ablation.json shape:
{
  "source": "grants.md",            // filename within docs/full/
  "remove_sections": ["Routing specifications"],   // whole "## Heading" .. next "## " span
  "strip_substrings": ["exact text to delete", ...]
}

Usage:
    python3 ablate.py --product tailscale-grants --task restrict-via-relay
"""
import argparse
import json
import re
from pathlib import Path

REPO_ROOT = Path(__file__).parent.parent


def remove_section(text: str, heading: str) -> str:
    pattern = re.compile(
        r"\n##\s+" + re.escape(heading) + r"\s*\n.*?(?=\n##\s+|\Z)",
        re.DOTALL,
    )
    new_text, n = pattern.subn("\n", text)
    if n != 1:
        raise SystemExit(f"expected exactly one '## {heading}' section, found {n}")
    return new_text


def strip_substring(text: str, substring: str) -> str:
    count = text.count(substring)
    if count != 1:
        raise SystemExit(
            f"expected exact substring to appear exactly once, found {count} times: "
            f"{substring[:80]!r}..."
        )
    return text.replace(substring, "")


def ablate(product: str, task: str):
    task_dir = REPO_ROOT / "products" / product / "tasks" / task
    spec = json.loads((task_dir / "ablation.json").read_text())

    full_path = REPO_ROOT / "products" / product / "docs" / "full" / spec["source"]
    text = full_path.read_text()

    for heading in spec.get("remove_sections", []):
        text = remove_section(text, heading)
    for substring in spec.get("strip_substrings", []):
        text = strip_substring(text, substring)

    text = re.sub(r"\n{3,}", "\n\n", text)

    # Degraded docs are task-specific (different tasks ablate different things from the same
    # shared full/ docs), so they live under the task, not the product -- a product-level
    # docs/degraded/ would get silently overwritten by whichever task last ran ablate.py.
    out_dir = task_dir / "docs" / "degraded"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_path = out_dir / spec["source"]
    out_path.write_text(text)
    print(f"ablated {full_path} -> {out_path}")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--task", required=True)
    args = ap.parse_args()
    ablate(args.product, args.task)
