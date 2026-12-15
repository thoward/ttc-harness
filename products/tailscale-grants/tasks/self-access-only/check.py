#!/usr/bin/env python3
"""Live checker for self-access-only, against Tailscale's real policy-validate API.

Unlike the restrict-via-relay task's check.py (an offline checker against documented semantics,
because the via/routing-path requirement turned out not to be verifiable through this API at all
-- see the harness README), this task's requirement is a pure reachability question, which the
real `acl/validate` API's `tests` mechanism genuinely can verify: whether a user can or can't
reach another user's devices. This is real execution, not a JSON-shape guess.

Requires TAILSCALE_API_KEY in the environment (acl:read scope).

Usage: check.py <path-to-answer.json>
Exit code 0 = pass, 1 = fail. Prints a one-line reason either way.
"""
import base64
import json
import os
import sys
import urllib.error
import urllib.request

ENDPOINT = "https://api.tailscale.com/api/v2/tailnet/-/acl/validate"

BASE_POLICY = {
    "groups": {"group:eng": ["alice@example.com", "bob@example.com"]},
    "tests": [
        {"src": "alice@example.com", "accept": ["alice@example.com:80"]},
        {"src": "alice@example.com", "deny": ["bob@example.com:80"]},
    ],
}


def check(answer_path: str) -> tuple[bool, str]:
    api_key = os.environ.get("TAILSCALE_API_KEY")
    if not api_key:
        return False, "TAILSCALE_API_KEY not set -- cannot run the live check"

    try:
        with open(answer_path) as f:
            grant = json.load(f)
    except FileNotFoundError:
        return False, "no answer.json was produced"
    except json.JSONDecodeError as e:
        return False, f"answer.json is not valid JSON: {e}"

    if not isinstance(grant, dict):
        return False, "answer.json must be a single JSON object, not a list or scalar"

    payload = dict(BASE_POLICY)
    payload["grants"] = [grant]

    req = urllib.request.Request(
        ENDPOINT, data=json.dumps(payload).encode(), method="POST",
        headers={"Content-Type": "application/json"},
    )
    auth = base64.b64encode(f"{api_key}:".encode()).decode()
    req.add_header("Authorization", f"Basic {auth}")

    try:
        with urllib.request.urlopen(req) as resp:
            status, body = resp.status, json.loads(resp.read())
    except urllib.error.HTTPError as e:
        return False, f"API error {e.code}: {e.read().decode()[:300]}"

    if status == 200 and not body:
        return True, "grant passes both live tests: alice reaches her own devices, not bob's"
    return False, f"live test(s) failed: {json.dumps(body)[:400]}"


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("usage: check.py <path-to-answer.json>", file=sys.stderr)
        sys.exit(2)
    ok, reason = check(sys.argv[1])
    print(("PASS: " if ok else "FAIL: ") + reason)
    sys.exit(0 if ok else 1)
