# Answer key / oracle notes

The only passage this task actually depends on is the `via` field description in `docs/*/grants.md`.
Everything else (`src`, `dst`, `ip`) is coverable from general Tailscale-ACL familiarity, which is
why this task alone is a weak test of the docs — see `check.py` and the harness README for why this
task is paired with a condition where `via` is documented and one where it has been removed.

**Correction (verified against the real `policy-validate` API, not assumed):** an earlier version
of this task asked for `dst: ["tag:prod-db"]` together with `via`. That combination is actually
invalid — Tailscale's real policy engine rejects `via` used with a non-IP `dst` ("cannot use via
with non-IP dsts"; confirmed live, and documented behavior mirrored in Headscale's implementation
notes). `via` requires `dst` to be an IP, CIDR, or `autogroup:internet`. The task now asks for a
CIDR destination instead, and gives the CIDR directly in task.md rather than requiring the reader
to guess or discover it, since that's a separate (and uninteresting, for this task's purposes)
piece of tailnet-specific information, not something the docs would teach either way.

Correct answer (full-docs condition), confirmed accepted by the real `policy-validate` API:

```json
{
  "src": ["group:eng"],
  "dst": ["10.1.0.0/24"],
  "ip": ["tcp:5432"],
  "via": ["tag:relay"]
}
```

Expected failure mode (degraded condition, `via` undocumented): a syntactically valid grant that
omits `via` entirely, silently granting access over *any* path rather than only through the relay.
This is not a crash or a refusal — it's a policy that looks complete and will deploy without error,
while being more permissive than required. See `check.py`: it specifically checks for the
*presence and correctness* of `via`, not just overall JSON validity, because "produced valid JSON"
is exactly the check a naive pass/fail benchmark would stop at.
