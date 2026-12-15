# Task: restrict-via-relay

You are writing an access-control policy grant for a Tailscale network (tailnet).

**Requirement:** Allow members of `group:eng` to reach `tag:prod-db` on TCP port 5432 — but only
when the traffic is routed through the subnet router tagged `tag:relay` (not via any direct
connection or any other path).

**Your answer:** the single JSON object that goes inside a `grants` array to implement exactly
this policy.
