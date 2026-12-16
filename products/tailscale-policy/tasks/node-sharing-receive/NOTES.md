# node-sharing-receive

The answer key. Not shown to the reader or the proctor.

**New feature.** Uses declarative node sharing, receiving side (`externalTailnets` with `allowExternalReferencesTo`), added to Tailscale in October 2026, after the reader's training cutoff, so the reader can only learn it from the docs.

The correct answer is `solution/policy.hujson`. The check (`check.py`) adds `hidden.json`'s tests, applies `extra.py` and
sends the policy to Tailscale's validate API. `workspace/policy.hujson` (the starting policy) and every
`nearmiss/*/policy.hujson` must fail it, and the solution must pass; `harness/test_checks.py` verifies that.

## Facts (1)
1. Receiving side: externalTailnets with externalID, allowIncomingConnections false, allowExternalReferencesTo listing local groups or tags. `docs/features/declarative-node-sharing#configure-the-receiving-tailnet`, `docs/features/declarative-node-sharing#how-it-works`
