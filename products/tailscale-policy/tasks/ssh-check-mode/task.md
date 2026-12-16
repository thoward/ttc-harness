# Task: ssh-check-mode

Set up Tailscale SSH to our web servers (`tag:web`) in `policy.hujson`:

- `group:eng` can SSH in as `ubuntu` without extra steps.
- `group:eng` can SSH in as `root` only after re-authenticating in the browser. Keep Tailscale's default re-authentication period; our plan doesn't allow a custom one.
- `group:contractors` can't SSH to `tag:web` as any user.

Add SSH tests to the policy file that prove the `group:eng` rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
