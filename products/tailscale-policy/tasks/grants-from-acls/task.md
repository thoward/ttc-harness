# Task: grants-from-acls

Our tailnet policy (`policy.hujson`) still uses the legacy `acls` section, and it lets the CI bot reach everything on our staging servers. Rewrite access control as grants, with no `acls` section left:

- `group:ci` can reach devices tagged `tag:staging` on TCP port 443 only.
- `group:eng` can reach `tag:staging` on TCP ports 22 and 443, and nothing else there.
- Nobody else gets access to `tag:staging`.

Keep the groups and tag owners as they are. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
