# Task: posture-failure-alerts

When a device fails `posture:financeMac`, its user should see a warning on the Tailscale client icon with this message: `Update macOS and Tailscale, then reconnect. Questions: #it-help`. The device should also be flagged with a badge in the admin console. Don't send push notifications.

Set this up in `policy.hujson`. Keep the posture's rules and the ledger grant as they are. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
