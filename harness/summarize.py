#!/usr/bin/env python3
"""Summarize a batch of results: one row per (task, condition), plus totals for a group of tasks.

TTC is the wall-clock time of a run, gated by the check: "competent" counts runs whose answer
passed. ILF is the number of questions asked of the proctor. Steps are the reader's tool calls,
and "docs read" is how many characters of documentation its Read/Grep/Glob calls returned.

Usage:
    python3 harness/summarize.py results/tailscale-policy-2026-12
    python3 harness/summarize.py results/tailscale-policy-2026-12 --runs node-sharing-receive
    python3 harness/summarize.py results/tailscale-policy-2026-12 \
        --group new=posture-failure-alerts,node-sharing-share,node-sharing-receive \
        --group control=grants-from-acls,ssh-check-mode
"""
import argparse
import json
from collections import defaultdict
from pathlib import Path
from statistics import mean


def row(label: str, runs: list[dict]) -> str:
    return (f"| {label} | {sum(r['passed'] for r in runs)}/{len(runs)} | {sum(r['ilf'] for r in runs)} "
            f"| {mean(r['ttc_seconds'] for r in runs):.0f} | {mean(r['steps'] for r in runs):.1f} "
            f"| {mean(r['docs_chars_read'] for r in runs) / 1000:.1f}k |")


HEADER = ("| {} | Competent | ILF (total) | TTC (s, mean) | Steps (mean) | Docs read (chars, mean) |\n"
          "|---|---:|---:|---:|---:|---:|")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("results", type=Path)
    ap.add_argument("--group", action="append", default=[], help="name=task1,task2,...")
    ap.add_argument("--runs", help="also list every run of this task, one row each")
    args = ap.parse_args()
    results = [json.loads(p.read_text()) for p in sorted(args.results.glob("*.json"))]
    cells = defaultdict(list)
    for r in results:
        cells[(r["task"], r["condition"])].append(r)

    print(HEADER.format("Task / docs"))
    for (task, cond), runs in sorted(cells.items()):
        print(row(f"{task} / {cond}", runs))

    for spec in args.group:
        name, tasks = spec.split("=", 1)
        tasks = tasks.split(",")
        print("\n" + HEADER.format(f"{name} / docs"))
        for cond in sorted({c for (_, c) in cells}):
            runs = [r for t in tasks for r in cells.get((t, cond), [])]
            if runs:
                print(row(f"{name} / {cond}", runs))

    if args.runs:
        print("\n| Docs | Competent | ILF | TTC (s) | Steps | Docs read (chars) | Run |\n|---|---|---:|---:|---:|---:|---|")
        for r in sorted((r for r in results if r["task"] == args.runs), key=lambda r: (r["condition"], r["run_id"])):
            print(f"| {r['condition']} | {'yes' if r['passed'] else 'no'} | {r['ilf']} | {r['ttc_seconds']:.0f} "
                  f"| {r['steps']} | {r['docs_chars_read']:,} | {r['run_id']} |")


if __name__ == "__main__":
    main()
