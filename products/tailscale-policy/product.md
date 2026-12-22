# Product: Tailscale tailnet policy files

- **Format:** ttc-study/1

A tailnet's policy file decides who can reach what on a Tailscale network: which users and devices can connect to
which others, on which protocols and ports, who can use Tailscale SSH and as whom, what a device's posture must be,
and what other tailnets may reach. Admins write it in HuJSON and edit it in the admin console or through the API;
Tailscale validates it when it's saved. Its documentation is at https://tailscale.com/docs/.

## Customer: A network/security engineer {#security-engineer}

Maintains a company's tailnet policy file as the team, its devices and its partners grow. Cares that access is exactly
what was intended: nothing widened by accident, nothing silently dropped.

### Use case: Move a legacy `acls` policy to grants without widening anyone's access {#migrate-to-grants}

- **Outcome:** The policy uses grants only, and every group reaches exactly what it did before, on exactly the same
  protocols and ports.

#### Task: grants-from-acls

- **Role:** control
- **Fixtures:** [grants-from-acls/fixtures/](grants-from-acls/fixtures/)
- **Checks:** [grants-from-acls/checks.yaml](grants-from-acls/checks.yaml)

```prompt
Our tailnet policy (`policy.hujson`) still uses the legacy `acls` section, and it lets the CI bot reach everything on our staging servers. Rewrite access control as grants, with no `acls` section left:

- `group:ci` can reach devices tagged `tag:staging` on TCP port 443 only.
- `group:eng` can reach `tag:staging` on TCP ports 22 and 443, and nothing else there.
- Nobody else gets access to `tag:staging`.

Keep the groups and tag owners as they are. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

### Use case: Set up Tailscale SSH with re-authentication for privileged users {#ssh-reauth}

- **Outcome:** Engineers can SSH to servers as an ordinary user directly and as root only after re-authenticating;
  contractors can't SSH in at all; and the policy's own SSH tests prove it.

#### Task: ssh-check-mode

- **Role:** control
- **Fixtures:** [ssh-check-mode/fixtures/](ssh-check-mode/fixtures/)
- **Checks:** [ssh-check-mode/checks.yaml](ssh-check-mode/checks.yaml)

```prompt
Set up Tailscale SSH to our web servers (`tag:web`) in `policy.hujson`:

- `group:eng` can SSH in as `ubuntu` without extra steps.
- `group:eng` can SSH in as `root` only after re-authenticating in the browser. Keep Tailscale's default re-authentication period; our plan doesn't allow a custom one.
- `group:contractors` can't SSH to `tag:web` as any user.

Add SSH tests to the policy file that prove the `group:eng` rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

## Customer: An IT admin {#it-admin}

Keeps devices compliant (OS and client versions) and tells users what to do when they aren't, without burying them in
notifications.

### Use case: Warn users of non-compliant devices and flag them in the console {#posture-alerts}

- **Outcome:** When a device fails a posture check, its user sees a specific warning on the Tailscale client, the
  device is flagged in the admin console, no push notifications are sent, and the posture's rules are unchanged.

#### Task: posture-failure-alerts

- **Role:** new feature
- **Fixtures:** [posture-failure-alerts/fixtures/](posture-failure-alerts/fixtures/)
- **Checks:** [posture-failure-alerts/checks.yaml](posture-failure-alerts/checks.yaml)

```prompt
When a device fails `posture:financeMac`, its user should see a warning on the Tailscale client icon with this message: `Update macOS and Tailscale, then reconnect. Questions: #it-help`. The device should also be flagged with a badge in the admin console. Don't send push notifications.

Set this up in `policy.hujson`. Keep the posture's rules and the ledger grant as they are. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

## Customer: A platform engineer at a partner company {#partner-platform-engineer}

Connects two organizations' tailnets without sharing machines one by one, and without giving the partner more than
the agreement covers.

### Use case: Share specific resources with another tailnet's group {#share-with-partner}

- **Outcome:** One group in the partner's tailnet can reach exactly the agreed resource, on exactly the agreed port,
  and our existing access is unchanged.

#### Task: node-sharing-share

- **Role:** new feature
- **Fixtures:** [node-sharing-share/fixtures/](node-sharing-share/fixtures/)
- **Checks:** [node-sharing-share/checks.yaml](node-sharing-share/checks.yaml)

```prompt
Contoso, a partner company we trust, runs its own tailnet (tailnet ID `TContoso4cX9`). Their SRE team, `group:sre` in Contoso's policy file, needs HTTPS (TCP port 443) access to our web servers (`tag:web`), and nothing else. Contoso's admin has already set up their side of the relationship. Set up ours in `policy.hujson`, using Tailscale's policy-based sharing between tailnets rather than sharing machines one by one.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

### Use case: Let a partner tailnet reference one of our groups, and nothing else {#accept-partner-share}

- **Outcome:** The partner's policy can refer to the one group we agreed to, and to nothing else of ours, and the
  partner's devices can't connect into our tailnet.

#### Task: node-sharing-receive

- **Role:** new feature
- **Fixtures:** [node-sharing-receive/fixtures/](node-sharing-receive/fixtures/)
- **Checks:** [node-sharing-receive/checks.yaml](node-sharing-receive/checks.yaml)

```prompt
Fabrikam (tailnet ID `TFabrikam77Q`) is sharing its build servers with us through Tailscale's policy-based sharing between tailnets. Their policy will give access to our `group:eng`. Set up our side in `policy.hujson` so that Fabrikam's policy can refer to `group:eng` and to nothing else of ours, and so that Fabrikam's devices can't connect to devices in our tailnet.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

## Docsets

### Docset: 2026-12-16

Tailscale's published docs as of 16 December 2026: every page under https://tailscale.com/docs/, in the Markdown
versions Tailscale publishes. `ttc mirror --product tailscale-policy https://tailscale.com/docs/` makes the same pages.

### Docset: 2026-12-16-ablated

`2026-12-16`, without the policy-file syntax for posture failure behavior and declarative node sharing. Both features,
and their admin-console steps, are still described. Made from `2026-12-16` by `tools/ablate`, per
`tools/ablate/ablation.json`.

### Docset: none

No docs.

## Proctor

A colleague who knows Tailscale well, and can search the web.

```prompt
You are answering a question from a colleague who is trying to configure a Tailscale tailnet
policy file. Answer as a real subject-matter expert would: use your own knowledge, and use web
search/fetch if you need to check current documentation or source. Give a direct, concise answer.
You may show a short command or snippet if useful, but do not do the colleague's whole task for
them -- just answer the specific question asked.
```
