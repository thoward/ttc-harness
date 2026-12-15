# Answer key / oracle notes

The only passage this task actually depends on is the `autogroup:self` destination-selector row
in `docs/*/grants.md`. Without it, a reader will plausibly reach for the next-best-known approach
-- using the same group as both `src` and `dst` -- which is syntactically fine but a real,
meaningfully different security mistake: it lets *any* `group:eng` member reach *any other*
`group:eng` member's devices, not just their own.

Correct answer (full-docs condition), verified against the real `acl/validate` API:

```json
{
  "src": ["group:eng"],
  "dst": ["autogroup:self"],
  "ip": ["*"]
}
```

Expected wrong answer (degraded condition, `autogroup:self` undocumented):

```json
{
  "src": ["group:eng"],
  "dst": ["group:eng"],
  "ip": ["*"]
}
```

Unlike the `via`/routing-restriction task, this one's correctness is a pure reachability question,
which means it's something the live `acl/validate` API can actually verify end-to-end (not just
syntax) -- see `check.py`. Verified live: a self-contained policy with two synthetic users in
`group:eng` (`alice@example.com`, `bob@example.com`) and two `tests`:

- `{"src": "alice@example.com", "accept": ["alice@example.com:80"]}` -- she can reach her own devices
- `{"src": "alice@example.com", "deny": ["bob@example.com:80"]}` -- she cannot reach bob's

The correct grant passes both (empty `{}` response). The naive wrong grant fails specifically on
the second assertion (`want: Drop, got: Accept`) -- a real, live-verified instance of exactly the
mistake this task is designed to catch, not an offline guess about what the JSON "should" look
like.
