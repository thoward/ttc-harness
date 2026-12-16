# ssh-check-mode

The answer key. Not shown to the reader or the proctor.

**Control.** Uses Tailscale SSH rules and `sshTests`, which predate the reader's training. A control: the regression doesn't touch the docs it needs.

The correct answer is `solution/policy.hujson`. The check (`check.py`) adds `hidden.json`'s tests and
sends the policy to Tailscale's validate API. `workspace/policy.hujson` (the starting policy) and every
`nearmiss/*/policy.hujson` must fail it, and the solution must pass; `harness/test_checks.py` verifies that.

## Facts (2)
1. SSH rules: action accept or check, src, dst, users. `docs/reference/syntax/policy-file#tailscale-ssh`, `docs/features/tailscale-ssh#check-mode`
2. sshTests: src, dst, accept, check, deny. `docs/reference/syntax/policy-file#ssh-tests`
