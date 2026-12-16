# posture-failure-alerts

The answer key. Not shown to the reader or the proctor.

**New feature.** Uses posture failure behavior (`onFailure`), added to Tailscale in October 2026, after the reader's training cutoff, so the reader can only learn it from the docs.

The correct answer is `solution/policy.hujson`. The check (`check.py`) adds `hidden.json`'s tests, applies `extra.py` and
sends the policy to Tailscale's validate API. `workspace/policy.hujson` (the starting policy) and every
`nearmiss/*/policy.hujson` must fail it, and the solution must pass; `harness/test_checks.py` verifies that.

## Facts (2)
1. Failure behavior needs the object syntax: assertions plus onFailure. `docs/reference/syntax/policy-file#recommended-syntax-for-postures`, `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-console-badges`
2. onFailure: showAlerts (badge-in-console, warn-in-client, notify-in-client) and endUserMessage. `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-warnings-and-notifications`
