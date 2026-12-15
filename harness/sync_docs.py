#!/usr/bin/env python3
"""Sync a real, published doc page into a product's docs/full/ directory, verbatim.

No summarization, no paraphrasing -- this fetches the live page and deterministically extracts
its actual text content (see _rsc_extract.py, which walks the page's own server-rendered React
element tree). What you get is exactly what's on the page today, reformatted as markdown.

Usage:
    python3 sync_docs.py --product tailscale-grants --url https://tailscale.com/docs/reference/syntax/grants --out grants.md
"""
import argparse
import datetime
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from _rsc_extract import extract_chunks, find_prose_root, render
import re

REPO_ROOT = Path(__file__).parent.parent


def sync(product: str, url: str, out_name: str):
    with tempfile.NamedTemporaryFile(suffix=".html", delete=False) as f:
        html_path = f.name
    subprocess.run(["curl", "-sL", url, "-o", html_path], check=True)

    chunks = extract_chunks(html_path)
    text = None
    for chunk in chunks:
        root = find_prose_root(chunk)
        if root is not None:
            text = re.sub(r"\n{3,}", "\n\n", render(root)).strip()
            break
    if text is None:
        raise SystemExit(f"could not find page content (ts-prose root) in {url}")

    out_dir = REPO_ROOT / "products" / product / "docs" / "full"
    out_dir.mkdir(parents=True, exist_ok=True)
    out_path = out_dir / out_name

    header = (
        f"<!-- Synced verbatim from {url} on {datetime.date.today().isoformat()} "
        f"via harness/sync_docs.py. Do not hand-edit; re-run sync_docs.py to refresh. -->\n\n"
    )
    out_path.write_text(header + text + "\n")
    print(f"synced {url} -> {out_path} ({len(text)} chars)")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--url", required=True)
    ap.add_argument("--out", required=True, help="output filename within docs/full/")
    args = ap.parse_args()
    sync(args.product, args.url, args.out)
