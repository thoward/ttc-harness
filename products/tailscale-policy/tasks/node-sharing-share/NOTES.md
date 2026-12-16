# node-sharing-share

The answer key. Not shown to the reader or the proctor.

**New feature.** Uses declarative node sharing, sharing side (`externalTailnets` and an external group in a grant's `src`), added to Tailscale in October 2026, after the reader's training cutoff, so the reader can only learn it from the docs.

The correct answer is `solution/policy.hujson`. The check (`check.py`) adds `hidden.json`'s tests, applies `extra.py` and
sends the policy to Tailscale's validate API. `workspace/policy.hujson` (the starting policy) and every
`nearmiss/*/policy.hujson` must fail it, and the solution must pass; `harness/test_checks.py` verifies that.

## Facts (2)
1. externalTailnets: alias, externalID, allowIncomingConnections true on the sharing side. `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`
2. External group syntax group://<alias>/<group> as a grant's src. `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`, `docs/reference/syntax/grants#syntax`
