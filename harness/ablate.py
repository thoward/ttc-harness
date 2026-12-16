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
  "strip_substrings": ["exact text to delete", ...],
  "remove_spans": [{"from": "start text", "to": "end text"}]   // "from" up to (not including) "to"
}

A product can also declare a whole-docs condition, shared by every task, in
products/<product>/ablations/<condition>.json. That's how you test one realistic docs version
(say, docs that lag a launch) across several tasks, with some tasks as controls that the
regression shouldn't touch. Output goes to products/<product>/docs/<condition>/: a full copy of
docs/full/ with the declared edits applied. Shape:
{
  "description": "what this condition simulates",
  "edits": [{"source": "path/within/full.md", <any of the removal keys above>}, ...],
  "must_not_contain": ["text", ...]   // fails if any of these survive anywhere in the copy
}

Usage:
    python3 ablate.py --product tailscale-grants --task restrict-via-relay
    python3 ablate.py --product tailscale-policy --condition regressed
"""
import argparse
import json
import re
import shutil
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


def remove_span(text: str, start: str, end: str) -> str:
    count = text.count(start)
    if count != 1:
        raise SystemExit(f"expected span start to appear exactly once, found {count} times: {start[:80]!r}")
    i = text.index(start)
    j = text.find(end, i + len(start))
    if j < 0:
        raise SystemExit(f"span end not found after {start[:60]!r}: {end[:80]!r}")
    return text[:i] + text[j:]


def apply_edits(text: str, spec: dict) -> str:
    for heading in spec.get("remove_sections", []):
        text = remove_section(text, heading)
    for substring in spec.get("strip_substrings", []):
        text = strip_substring(text, substring)
    for span in spec.get("remove_spans", []):
        text = remove_span(text, span["from"], span["to"])
    return re.sub(r"\n{3,}", "\n\n", text)


def ablate_condition(product: str, condition: str):
    product_dir = REPO_ROOT / "products" / product
    spec = json.loads((product_dir / "ablations" / f"{condition}.json").read_text())
    full_dir = product_dir / "docs" / "full"
    out_dir = product_dir / "docs" / condition
    if out_dir.exists():
        shutil.rmtree(out_dir)
    shutil.copytree(full_dir, out_dir)
    for edit in spec["edits"]:
        path = out_dir / edit["source"]
        before = path.read_text()
        after = apply_edits(before, edit)
        if after == before:
            raise SystemExit(f"declared edits changed nothing in {edit['source']}")
        path.write_text(after)
        print(f"ablated {edit['source']}")
    survivors = [f"{p.relative_to(out_dir)}: {needle!r}" for p in out_dir.rglob("*") if p.is_file()
                 for needle in spec.get("must_not_contain", []) if needle in p.read_text()]
    if survivors:
        raise SystemExit("still documented after ablation:\n  " + "\n  ".join(survivors))
    print(f"{condition}: {len(spec['edits'])} pages edited -> {out_dir}")


def ablate(product: str, task: str):
    task_dir = REPO_ROOT / "products" / product / "tasks" / task
    spec = json.loads((task_dir / "ablation.json").read_text())

    full_path = REPO_ROOT / "products" / product / "docs" / "full" / spec["source"]
    text = full_path.read_text()

    text = apply_edits(text, spec)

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
    group = ap.add_mutually_exclusive_group(required=True)
    group.add_argument("--task", help="produce this task's docs/degraded/ from its ablation.json")
    group.add_argument("--condition", help="produce products/<product>/docs/<condition>/ from ablations/<condition>.json")
    args = ap.parse_args()
    if args.task:
        ablate(args.product, args.task)
    else:
        ablate_condition(args.product, args.condition)
