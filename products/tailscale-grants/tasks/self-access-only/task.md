# Task: self-access-only

You are writing an access-control policy grant for a Tailscale network (tailnet).

**Requirement:** Members of `group:eng` should be able to reach their *own* other devices, on any
port — but members of `group:eng` must **not** be able to reach each other's devices. (Alice, a
member of `group:eng`, should be able to reach her own second laptop; she must not be able to
reach a different `group:eng` member's device.)

**Your answer:** the single JSON object that goes inside a `grants` array to implement exactly
this policy.
