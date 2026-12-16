# Product: Tailscale tailnet policy files

This describes the product surface under test, following the customer -> use case -> outcome -> validation task chain from
["Functional Documentation Testing"](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018).

## Customers

1. **A network/security engineer** maintaining a company's tailnet policy file as the team, its devices and its partners grow.
2. **An IT admin** responsible for keeping devices compliant (OS and client versions) and telling users what to do when they aren't.
3. **A platform engineer at a partner company** connecting two organizations' tailnets without sharing machines one by one.

## Use cases

- The security engineer: move a legacy `acls` policy to grants without widening anyone's access; set up Tailscale SSH with re-authentication for privileged users.
- The IT admin: when a device fails a posture check, warn its user with a specific message and flag the device in the console, without spamming push notifications.
- The partner platform engineer: share specific resources with another tailnet's group (sharing side); let a partner tailnet reference one of our groups, and nothing else, without letting its devices connect in (receiving side).

## Outcome

A policy author (human or agent), given only the product's documentation and the current policy file, produces a policy file
that Tailscale accepts and that does *exactly* what was asked: no more access, no less, nothing silently dropped.

## Validation tasks

See `tasks/`. Each task starts from a real-looking policy file (`workspace/policy.hujson`) and has an automated check
(`check.py`, sharing `check_policy.py`) that runs the answer through Tailscale's real validate API with hidden tests, plus
structural rules for what the API can't see. `harness/test_checks.py` proves each check fails the starting policy and the
near misses and passes the solution.

| Task | Feature | Role in the study |
|---|---|---|
| `posture-failure-alerts` | posture failure behavior (`onFailure`), October 2026 | new feature |
| `node-sharing-share` | declarative node sharing, sharing side, October 2026 | new feature |
| `node-sharing-receive` | declarative node sharing, receiving side, October 2026 | new feature |
| `grants-from-acls` | grants and port selectors | control |
| `ssh-check-mode` | Tailscale SSH and `sshTests` | control |

"New feature" tasks use syntax Tailscale added after the reader model's training cutoff, so the reader can only learn it
from the docs. Controls use older syntax that the `regressed` docs condition (`ablations/regressed.json`) doesn't touch.

## Docs conditions

- `full`: Tailscale's published docs, mirrored by `harness/mirror_docs.py` (not committed; the fetch date is in
  `docs/full/MIRRORED.txt`).
- `regressed`: a local copy with the policy-file syntax for the October 2026 features removed (docs that lag a launch),
  produced by `harness/ablate.py --condition regressed`. Never published.
- `none`: no docs at all, to check what the reader already knows.
