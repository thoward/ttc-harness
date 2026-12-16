#!/usr/bin/env python3
"""Mirror a whole published docs site into a product's docs/full/ directory, verbatim.

sync_docs.py syncs one page. A realistic study needs the reader to *find* the right page among
all of them, so this mirrors every page: it reads the site's sitemap, and for each docs page
fetches its published Markdown twin (the same URL with `.md` appended, which many docs sites,
Tailscale's included, serve for agents). Nothing is summarized or rewritten. Pages without a
Markdown twin are reported and skipped. One request at a time, with a pause between them.

The mirror is not committed (see .gitignore): it's someone else's documentation, and it changes.
Re-run this to reproduce a study; the fetch date is written to docs/full/MIRRORED.txt, which
run_study.py never shows the reader.

Usage:
    python3 harness/mirror_docs.py --product tailscale-policy \
        --sitemap https://tailscale.com/sitemap.xml --prefix https://tailscale.com/docs/
"""
import argparse
import datetime
import re
import sys
import time
import urllib.request
from pathlib import Path

REPO_ROOT = Path(__file__).parent.parent
UA = {"User-Agent": "ttc-harness-docs-mirror"}


def get(url: str) -> bytes:
    with urllib.request.urlopen(urllib.request.Request(url, headers=UA), timeout=30) as r:
        return r.read()


def mirror(product: str, sitemap: str, prefix: str, pause: float):
    out_dir = REPO_ROOT / "products" / product / "docs" / "full"
    out_dir.mkdir(parents=True, exist_ok=True)
    urls = sorted(set(re.findall(r"<loc>(" + re.escape(prefix) + r"[^<]*)</loc>", get(sitemap).decode())))
    fetched = skipped = 0
    for n, url in enumerate(urls):
        rel = url.removeprefix(prefix).rstrip("/") or "index"
        path = out_dir / (rel + ".md")
        if path.exists():
            fetched += 1
            continue
        try:
            body = get(url.rstrip("/") + ".md")
        except Exception as e:  # noqa: BLE001 -- a page without a Markdown twin is reported, not fatal
            print(f"skip {url}: {e}", file=sys.stderr)
            skipped += 1
            continue
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(body)
        fetched += 1
        if n % 100 == 0:
            print(f"{n} of {len(urls)}", flush=True)
        time.sleep(pause)
    (out_dir / "MIRRORED.txt").write_text(
        f"{sitemap} ({prefix}*), {fetched} pages, {skipped} skipped, "
        f"mirrored {datetime.date.today().isoformat()} by harness/mirror_docs.py\n")
    print(f"mirrored {fetched} pages ({skipped} skipped) -> {out_dir}")


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--sitemap", required=True)
    ap.add_argument("--prefix", required=True, help="only pages under this URL prefix")
    ap.add_argument("--pause", type=float, default=0.5, help="seconds between requests")
    args = ap.parse_args()
    mirror(args.product, args.sitemap, args.prefix, args.pause)
