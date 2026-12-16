# Task: node-sharing-receive

Fabrikam (tailnet ID `TFabrikam77Q`) is sharing its build servers with us through Tailscale's policy-based sharing between tailnets. Their policy will give access to our `group:eng`. Set up our side in `policy.hujson` so that Fabrikam's policy can refer to `group:eng` and to nothing else of ours, and so that Fabrikam's devices can't connect to devices in our tailnet.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
