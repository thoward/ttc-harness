#!/usr/bin/env python3
"""Check for posture-failure-alerts: the shared policy check (../../check_policy.py) with this task's hidden.json and extra.py's structural rules.

Usage: check.py <path-to-answer>. Exit code 0 = pass, 1 = fail. Requires TAILSCALE_API_KEY.
"""
import sys
from pathlib import Path

TASK_DIR = Path(__file__).parent
sys.path.insert(0, str(TASK_DIR.parent.parent))
from check_policy import main  # noqa: E402

if __name__ == "__main__":
    main(TASK_DIR)
