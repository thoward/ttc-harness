# Product: Tailscale access-control policies (grants syntax)

This describes the product surface under test, following the customer -> use case -> outcome -> validation task chain from
["Functional Documentation Testing"](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018).

## Customers (pick three)

1. **A network/security engineer** maintaining a company's tailnet access-control policy as the team and its services grow.
2. **An SRE** who wants policy changes to go through the same CI/review process as any other infrastructure change, rather than being hand-edited in a web console.
3. **A support engineer** triaging a "why can't service A reach service B" ticket, who needs to read and reason about an existing policy they didn't write.

## Use cases (about three each)

- The security engineer: add a new team's access without widening anyone else's; require that a particular class of traffic always go through a specific relay/subnet router rather than any direct path; express application-layer (not just network-layer) permissions for a new internal tool.
- The SRE: express a policy change as a reviewable diff; validate a policy change offline before it reaches production; know which fields are required versus optional so a generated policy isn't silently incomplete.
- The support engineer: read an existing grant and correctly state who can reach what, and by which path; distinguish "no access" from "access, but only via a specific route"; identify when a reported symptom is actually a routing restriction working as intended, not a bug.

## Outcome

A policy author (human or agent), given only the product's documentation, produces a grant that implements *exactly* the intended access — no more, no less — including any routing constraints, with nothing silently dropped.

## Validation tasks

See `tasks/`. Each task is a concrete access-control requirement with an automated, deterministic check (`check.py`) against the produced policy JSON.
