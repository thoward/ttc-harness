#!/usr/bin/env python3
"""Test the tests: every task's check.py must fail the starting point and every near miss, and pass
the known-correct solution. A check that passes everything (or nothing) measures nothing.

For each task in a product that has a solution/ directory:
  - workspace/<file>        (what the reader starts from)  -> must FAIL
  - nearmiss/*/<file>       (plausible wrong answers)       -> must FAIL
  - solution/<file>         (the correct answer)            -> must PASS

Usage:
    python3 harness/test_checks.py --product tailscale-policy
"""
import argparse
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).parent.parent


def run_check(task_dir: Path, answer: Path) -> tuple[bool, str]:
    r = subprocess.run([sys.executable, str(task_dir / "check.py"), str(answer)],
                       capture_output=True, text=True)
    return r.returncode == 0, (r.stdout.strip() or r.stderr.strip())


def main(product: str) -> int:
    bad = 0
    for task_dir in sorted((REPO_ROOT / "products" / product / "tasks").iterdir()):
        if not (task_dir / "solution").is_dir():
            continue
        cases = [("solution", p, True) for p in sorted((task_dir / "solution").iterdir())]
        cases += [("start", p, False) for p in sorted((task_dir / "workspace").iterdir())]
        cases += [(f"nearmiss/{d.name}", p, False)
                  for d in sorted((task_dir / "nearmiss").iterdir()) for p in sorted(d.iterdir())]
        for label, path, should_pass in cases:
            passed, out = run_check(task_dir, path)
            ok = passed == should_pass
            bad += not ok
            print(f"{'ok ' if ok else 'BAD'} {task_dir.name:24} {label:28} {out[:110]}")
    print("all checks behave" if not bad else f"{bad} check(s) misbehave")
    return 1 if bad else 0


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    sys.exit(main(ap.parse_args().product))
