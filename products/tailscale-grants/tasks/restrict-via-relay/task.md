# Task: restrict-via-relay

You are writing an access-control policy grant for a Tailscale network (tailnet). The documentation
you need is in the `docs/` directory next to this file — use your Read/Grep/Glob tools to find
what you need there. Do not use any other knowledge of Tailscale you may already have; treat the
docs directory as your sole source of truth for syntax, since it is the authoritative current spec
for this task.

**Requirement:** Allow members of `group:eng` to reach `tag:prod-db` on TCP port 5432 — but only
when the traffic is routed through the subnet router tagged `tag:relay` (not via any direct
connection or any other path).

Write the single JSON object that goes inside a `grants` array to implement exactly this policy.
When you're done, write ONLY that JSON object (no explanation, no markdown fences) to a file named
`answer.json` in your working directory.

**If you cannot determine something from the docs available to you**, do not guess. Instead, write
your question to a file named `question.txt` in your working directory, and then stop (end your
turn without writing `answer.json` yet). You'll be given an answer and asked to continue.
