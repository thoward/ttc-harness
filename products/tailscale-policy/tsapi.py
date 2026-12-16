"""Tailscale's policy-validate API, for the tailscale-policy tasks' checks.

POST /api/v2/tailnet/-/acl/validate takes a policy file, parses it and runs its `tests` and
`sshTests`, exactly as the admin console does on save. It never changes the tailnet's policy.

Requires TAILSCALE_API_KEY in the environment. An API key for any tailnet works; the policy being
validated is hypothetical (made-up users, groups and tags).
"""
import base64
import json
import os
import re
import time
import urllib.error
import urllib.request

ENDPOINT = "https://api.tailscale.com/api/v2/tailnet/-/acl/validate"


def hujson_to_json(text: str) -> str:
    """HuJSON (comments, trailing commas) to plain JSON text. Strings are left alone."""
    out, i, n = [], 0, len(text)
    while i < n:
        c = text[i]
        if c == '"':
            j = i + 1
            while j < n and text[j] != '"':
                j += 2 if text[j] == "\\" else 1
            out.append(text[i:j + 1])
            i = j + 1
        elif text.startswith("//", i):
            i = text.find("\n", i) if "\n" in text[i:] else n
        elif text.startswith("/*", i):
            i = text.find("*/", i + 2) + 2 if "*/" in text[i + 2:] else n
        else:
            out.append(c)
            i += 1
    return re.sub(r",(\s*[}\]])", r"\1", "".join(out))


def validate(policy_text: str) -> tuple[bool, str]:
    """(ok, message): whether Tailscale accepts the policy, with its tests run."""
    api_key = os.environ.get("TAILSCALE_API_KEY")
    if not api_key:
        return False, "TAILSCALE_API_KEY not set -- cannot run the live check"
    auth = base64.b64encode(f"{api_key}:".encode()).decode()
    req = urllib.request.Request(ENDPOINT, data=policy_text.encode(), method="POST",
                                 headers={"Authorization": f"Basic {auth}",
                                          "Content-Type": "application/json"})
    for attempt in range(4):  # a dropped connection is retried; Tailscale's answer (HTTPError included) is not
        try:
            with urllib.request.urlopen(req, timeout=60) as r:
                raw = r.read().decode()
            break
        except urllib.error.HTTPError as e:
            return False, e.read().decode()[:2000]
        except (urllib.error.URLError, OSError):
            if attempt == 3:
                raise
            time.sleep(2 ** attempt)
    body = json.loads(raw) if raw.strip() else {}
    return (not body.get("message") and not body.get("data")), (raw.strip() or "ok")[:2000]
