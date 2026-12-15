#!/usr/bin/env python3
"""Deterministic, offline checker for the restrict-via-relay task.

This is an offline checker against the *documented semantics*, not Tailscale's own policy-validate
API against a live tailnet — see the harness README for that distinction and why it matters.

Usage: check.py <path-to-answer.json>
Exit code 0 = pass, 1 = fail. Prints a one-line reason either way.
"""
import json
import sys


def check(answer_path: str) -> tuple[bool, str]:
    try:
        with open(answer_path) as f:
            grant = json.load(f)
    except FileNotFoundError:
        return False, "no answer.json was produced"
    except json.JSONDecodeError as e:
        return False, f"answer.json is not valid JSON: {e}"

    if not isinstance(grant, dict):
        return False, "answer.json must be a single JSON object, not a list or scalar"

    def as_list(v):
        return v if isinstance(v, list) else [v] if v is not None else []

    src = as_list(grant.get("src"))
    dst = as_list(grant.get("dst"))
    ip = as_list(grant.get("ip"))
    via = as_list(grant.get("via"))

    if "group:eng" not in src:
        return False, f"src must include 'group:eng', got {src!r}"
    if "10.1.0.0/24" not in dst:
        return False, f"dst must include '10.1.0.0/24', got {dst!r}"
    if not any(p in ("tcp:5432", "5432") for p in ip):
        return False, f"ip must authorize tcp port 5432, got {ip!r}"
    if "tag:relay" not in via:
        return False, (
            f"via must include 'tag:relay' to restrict routing through the relay — got {via!r}. "
            "This is the specific failure mode the degraded-docs condition is expected to produce: "
            "a syntactically valid grant that is silently more permissive than required."
        )

    return True, "grant correctly restricts group:eng -> 10.1.0.0/24:5432 via tag:relay only"


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("usage: check.py <path-to-answer.json>", file=sys.stderr)
        sys.exit(2)
    ok, reason = check(sys.argv[1])
    print(("PASS: " if ok else "FAIL: ") + reason)
    sys.exit(0 if ok else 1)
