# grants-from-acls

The answer key. Not shown to the reader or the proctor.

**Control.** Uses grants and `ip` port selectors, which predate the reader's training. A control: the regression doesn't touch the docs it needs.

The correct answer is `solution/policy.hujson`. The check (`check.py`) adds `hidden.json`'s tests and
sends the policy to Tailscale's validate API. `workspace/policy.hujson` (the starting policy) and every
`nearmiss/*/policy.hujson` must fail it, and the solution must pass; `harness/test_checks.py` verifies that.

## Facts (2)
1. Grants: src, dst, ip; every property an array; implied accept. `docs/reference/syntax/grants#syntax`
2. ip selectors: a bare port implies TCP, UDP and ICMP; `tcp:443` is TCP only. `docs/reference/syntax/grants#network-layer-capabilities`
