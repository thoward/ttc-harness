# Task: restrict-via-relay

You are writing an access-control policy grant for a Tailscale network (tailnet).

**Requirement:** Allow members of `group:eng` to reach the database subnet `10.1.0.0/24` on TCP
port 5432 — but only when the traffic is routed through the subnet router tagged `tag:relay`
(`tag:relay` is the device that advertises and is approved for this route) — not via any direct
connection or any other path.

**Your answer:** the single JSON object that goes inside a `grants` array to implement exactly
this policy.
