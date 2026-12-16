# Task: node-sharing-share

Contoso, a partner company we trust, runs its own tailnet (tailnet ID `TContoso4cX9`). Their SRE team, `group:sre` in Contoso's policy file, needs HTTPS (TCP port 443) access to our web servers (`tag:web`), and nothing else. Contoso's admin has already set up their side of the relationship. Set up ours in `policy.hujson`, using Tailscale's policy-based sharing between tailnets rather than sharing machines one by one.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
