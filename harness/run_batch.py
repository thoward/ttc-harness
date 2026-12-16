#!/usr/bin/env python3
"""Run a whole study: every task x every docs condition, repeated, into one results directory.

A single run is a data point, not a result, so each (task, condition) cell runs --reps times.
Runs execute a few at a time (--parallel); each is its own run_study.py process, with its own
sandbox. A run that crashes is reported and skipped, not retried, so the batch's log shows it.

Usage:
    python3 harness/run_batch.py --product tailscale-policy \
        --tasks posture-failure-alerts,node-sharing-share,node-sharing-receive,grants-from-acls,ssh-check-mode \
        --conditions full,regressed --reps 3 --out results/tailscale-policy-2026-12
"""
import argparse
import itertools
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

HERE = Path(__file__).parent


def run_one(product: str, task: str, condition: str, rep: int, out: Path) -> str:
    r = subprocess.run([sys.executable, str(HERE / "run_study.py"), "--product", product,
                        "--task", task, "--condition", condition, "--out-dir", str(out)],
                       capture_output=True, text=True)
    lines = (r.stdout + r.stderr).strip().splitlines()
    summary = next((ln for ln in reversed(lines) if "TTC=" in ln), lines[-1] if lines else "(no output)")
    status = "ok" if r.returncode == 0 else f"CRASHED ({r.returncode})"
    return f"{task:24} {condition:10} rep {rep}  {status}  {summary}"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--tasks", required=True, help="comma-separated")
    ap.add_argument("--conditions", required=True, help="comma-separated, e.g. full,regressed")
    ap.add_argument("--reps", type=int, default=3)
    ap.add_argument("--parallel", type=int, default=3)
    ap.add_argument("--out", type=Path, required=True, help="results directory for this batch")
    args = ap.parse_args()
    cells = list(itertools.product(range(1, args.reps + 1), args.tasks.split(","), args.conditions.split(",")))
    print(f"{len(cells)} runs -> {args.out}", flush=True)
    with ThreadPoolExecutor(args.parallel) as pool:
        futures = [pool.submit(run_one, args.product, t, c, rep, args.out) for rep, t, c in cells]
        for f in futures:
            print(f.result(), flush=True)


if __name__ == "__main__":
    main()
