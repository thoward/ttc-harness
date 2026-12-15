#!/usr/bin/env python3
"""DRAFT, UNTESTED -- live checker against Tailscale's real policy-validate API.

Not yet run against the real endpoint (blocked on TAILSCALE_API_KEY being available). This is a
best-effort implementation from reading Tailscale's public API docs (POST
/api/v2/tailnet/{tailnet}/acl/validate, which evaluates a self-contained policy file -- grants/acls
plus "tests" -- without touching the live tailnet or needing real connected devices).

OPEN QUESTION this script exists to answer empirically: classic ACL `tests` check reachability
(src is accept/deny'd to a dst:port) -- it's unclear whether that can express a *routing-path*
constraint like "only via tag:relay, not any direct connection." This script submits BOTH the
complete grant (with `via`) and the incomplete one (without `via`) with the SAME `tests` block and
reports whether the API distinguishes them at all. If it doesn't, `tests` can't verify this specific
requirement and a different live-check design is needed (e.g. this may just become a syntax/schema
validity check rather than a full semantic one -- see the blog post's "Limits" section either way).

Usage (once TAILSCALE_API_KEY is set):
    python3 check_live_DRAFT.py <path-to-answer.json>
"""
import json
import os
import sys
import urllib.request
import urllib.error

ENDPOINT = "https://api.tailscale.com/api/v2/tailnet/-/acl/validate"

# Minimal, self-contained tailnet definitions needed for the grant's selectors to resolve.
# Using a placeholder identity since validate doesn't need a real connected device.
BASE_POLICY = {
    "groups": {"group:eng": ["placeholder@example.com"]},
    "tagOwners": {
        "tag:prod-db": ["group:eng"],
        "tag:relay": ["group:eng"],
    },
    "tests": [
        {"src": "placeholder@example.com", "accept": ["tag:prod-db:5432"]},
    ],
}


def validate(grant: dict) -> dict:
    api_key = os.environ.get("TAILSCALE_API_KEY")
    if not api_key:
        raise SystemExit("TAILSCALE_API_KEY not set")

    payload = dict(BASE_POLICY)
    payload["grants"] = [grant]

    req = urllib.request.Request(
        ENDPOINT,
        data=json.dumps(payload).encode(),
        method="POST",
        headers={"Content-Type": "application/json"},
    )
    # Basic auth, API key as username, empty password -- per Tailscale's documented convention.
    import base64
    auth = base64.b64encode(f"{api_key}:".encode()).decode()
    req.add_header("Authorization", f"Basic {auth}")

    try:
        with urllib.request.urlopen(req) as resp:
            return {"status": resp.status, "body": json.loads(resp.read())}
    except urllib.error.HTTPError as e:
        return {"status": e.code, "body": e.read().decode()}


if __name__ == "__main__":
    if len(sys.argv) == 2:
        grant = json.loads(open(sys.argv[1]).read())
        print(json.dumps(validate(grant), indent=2))
    else:
        # Exploratory mode: compare with-via vs without-via against the SAME tests block.
        with_via = {"src": ["group:eng"], "dst": ["tag:prod-db"], "ip": ["tcp:5432"], "via": ["tag:relay"]}
        without_via = {"src": ["group:eng"], "dst": ["tag:prod-db"], "ip": ["tcp:5432"]}
        print("--- WITH via ---")
        print(json.dumps(validate(with_via), indent=2))
        print("--- WITHOUT via ---")
        print(json.dumps(validate(without_via), indent=2))
        print("--- If these two responses are identical, 'tests' cannot verify the via "
              "constraint and this checker design needs to change. ---")
