"""The shared check for every tailscale-policy task. Each task's check.py calls check(TASK_DIR, ANSWER).

The reader's answer is a complete tailnet policy file (HuJSON). It passes only if all of these hold:

1. It parses.
2. It meets the task's structural rules: hidden.json's `absent`/`present` sections, and the
   task's extra.py, if it has one. These exist because Tailscale's validate API can't see
   everything a requirement cares about -- for example, which local groups another tailnet may
   reference. A policy missing that allowlist validates cleanly.
3. With the task's hidden `tests`/`sshTests` added (the reader never sees them), Tailscale's real
   validate API accepts it. That's the same check the admin console runs when you save a policy:
   it parses the file and runs its tests. It never changes the tailnet's actual policy.

Requires TAILSCALE_API_KEY in the environment (see tsapi.py).
"""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import tsapi  # noqa: E402


def check(task_dir: Path, answer_path: str) -> tuple[bool, str]:
    try:
        text = Path(answer_path).read_text()
    except FileNotFoundError:
        return False, "no answer.json was produced"
    try:
        pol = json.loads(tsapi.hujson_to_json(text))
    except ValueError as e:
        return False, f"the policy does not parse: {e}"
    if not isinstance(pol, dict):
        return False, "the answer is not a policy file (a single JSON object)"

    hidden = json.loads((task_dir / "hidden.json").read_text())
    for key in hidden.get("absent", []):
        if key in pol:
            return False, f"the policy still has a {key!r} section"
    for key in hidden.get("present", []):
        if not pol.get(key):
            return False, f"the policy has no {key!r} section"

    extra = task_dir / "extra.py"
    if extra.exists():  # the task's own structural rules: check(policy) returns what's wrong, or None
        scope = {}
        exec(compile(extra.read_text(), str(extra), "exec"), scope)
        wrong = scope["check"](pol)
        if wrong:
            return False, wrong

    for key in ("tests", "sshTests"):
        if hidden.get(key):
            pol[key] = pol.get(key, []) + hidden[key]
    ok, msg = tsapi.validate(json.dumps(pol))
    if not ok:
        return False, f"Tailscale rejected the policy: {msg}"
    return True, "Tailscale accepted the policy and its hidden tests pass"


def main(task_dir: Path):
    if len(sys.argv) != 2:
        print("usage: check.py <path-to-answer>", file=sys.stderr)
        sys.exit(2)
    ok, reason = check(task_dir, sys.argv[1])
    print(("PASS: " if ok else "FAIL: ") + reason)
    sys.exit(0 if ok else 1)
