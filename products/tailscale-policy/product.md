# Product: Tailscale tailnet policy files

- **Format:** ttc-study/1

This document is the study, written to the TTC Study Format ([SPEC.md](../../SPEC.md)). It follows the chain from
["Functional Documentation Testing"](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018):
a product has **customers**; each has **use cases**; each use case produces an **outcome**; and each outcome has
**tasks** whose **checks** prove whether it happened. Each task gives the exact prompt the participant receives, links to
its input fixtures (the starting state) and its checks (a YAML file in the task's own directory saying what the
ending state must be), and lists the output fixtures, ending states with known outcomes, that prove those checks work.
The prose is for people; `ttc` reads the headings, fields and prompt blocks. Run
`ttc show --product tailscale-policy` to see what it parsed.

The product surface is Tailscale's [tailnet policy file](https://tailscale.com/docs/features/tailnet-policy-file), which
controls who can reach what on a tailnet. In every task the participant edits a policy file, and every task's checks
send the result to Tailscale's real validate API, the same check the admin console runs when you save a policy.

Two kinds of task:

- **New feature** tasks use policy-file syntax Tailscale shipped in October 2026, after the participant model's training
  cutoff. The participant can only learn it from the docs, so these tasks measure the docs.
- **Control** tasks use older syntax the participant may already know, and that the ablation doesn't touch. If a
  control moves between docsets, something other than the docs changed.

## Docsets

Each docset is a directory under `docsets/`. How one is produced is outside `ttc`: this product's are made by the tools
in `tools/` (see the README).

A docset is named for the date its docs were fetched, so a study's results say which docs they came from.

### Docset: 2026-12-16

Tailscale's published docs as of 16 December 2026: every page under https://tailscale.com/docs/, as the Markdown twin
Tailscale publishes for agents. Made by `tools/mirror`; not committed, since it's Tailscale's content.
`docsets/2026-12-16/.mirrored` records the fetch, and the participant never sees it.

### Docset: 2026-12-16-ablated

`2026-12-16`, with one realistic regression: the policy-file syntax for October 2026's posture failure behavior and
declarative node sharing is removed, as if the docs lagged the launch. Every feature is still described, and its
admin-console steps are still there. Made from `2026-12-16` by `tools/ablate`, per `tools/ablate/ablation.json`. Local
only: never published, never presented as Tailscale's documentation.

### Docset: none

No docs at all. Measures what the participant already knows.

## Proctor

The proctor stands in for the expert a user would actually ask: an engineer, a peer, a support person. It isn't limited
to the docs: it uses its own knowledge and the open web, including Tailscale's live docs. It never sees this document,
so it doesn't know the answer key or the checks. Every question it answers is one ILF.

```prompt
You are answering a question from a colleague who is trying to configure a Tailscale tailnet
policy file. Answer as a real subject-matter expert would: use your own knowledge, and use web
search/fetch if you need to check current documentation or source. Give a direct, concise answer.
You may show a short command or snippet if useful, but do not do the colleague's whole task for
them -- just answer the specific question asked.
```

Every task's checks begin and end the same way, with two shared files. [`checks/policy-edited.yaml`](checks/policy-edited.yaml):
the participant changed something, and `policy.hujson` is still a policy file. [`checks/tailscale-accepts.yaml`](checks/tailscale-accepts.yaml):
Tailscale's real validate API accepts the policy, with the task's hidden tests added. In between, each task checks what
the API can't see.

## Customer: A network/security engineer {#security-engineer}

Maintains a company's tailnet policy file as the team, its devices and its partners grow. Cares that access is exactly
what was intended: nothing widened by accident, nothing silently dropped.

### Use case: Move a legacy `acls` policy to grants without widening anyone's access {#migrate-to-grants}

- **Outcome:** The policy uses grants only, and every group reaches exactly what it did before, on exactly the same
  protocols and ports.

#### Task: grants-from-acls

- **Role:** control
- **Input:** [grants-from-acls/fixtures/input/](grants-from-acls/fixtures/input/)
- **Checks:** [grants-from-acls/checks.yaml](grants-from-acls/checks.yaml)

Grants and `ip` port selectors predate the participant's training, and the ablation doesn't touch them.

The answer key is [`grants-from-acls/fixtures/output/solution/policy.hujson`](grants-from-acls/fixtures/output/solution/policy.hujson). What a participant needs:

1. Grants: `src`, `dst`, `ip`; every property is an array; accept is implied. `docs/reference/syntax/grants#syntax`
2. `ip` selectors: a bare port means TCP, UDP and ICMP; `tcp:443` is TCP only.
   `docs/reference/syntax/grants#network-layer-capabilities`

```prompt
Our tailnet policy (`policy.hujson`) still uses the legacy `acls` section, and it lets the CI bot reach everything on our staging servers. Rewrite access control as grants, with no `acls` section left:

- `group:ci` can reach devices tagged `tag:staging` on TCP port 443 only.
- `group:eng` can reach `tag:staging` on TCP ports 22 and 443, and nothing else there.
- Nobody else gets access to `tag:staging`.

Keep the groups and tag owners as they are. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

##### Output fixtures

- no-answer `grants-from-acls/fixtures/input/`: the starting policy, unchanged
- competent `grants-from-acls/fixtures/output/solution/`: the answer key
- wrong `grants-from-acls/fixtures/output/nearmiss-acls-kept/`: right access, but still written as `acls`
- wrong `grants-from-acls/fixtures/output/nearmiss-port-no-proto/`: `443` instead of `tcp:443`, which also allows UDP

### Use case: Set up Tailscale SSH with re-authentication for privileged users {#ssh-reauth}

- **Outcome:** Engineers can SSH to servers as an ordinary user directly and as root only after re-authenticating;
  contractors can't SSH in at all; and the policy's own SSH tests prove it.

#### Task: ssh-check-mode

- **Role:** control
- **Input:** [ssh-check-mode/fixtures/input/](ssh-check-mode/fixtures/input/)
- **Checks:** [ssh-check-mode/checks.yaml](ssh-check-mode/checks.yaml)

Tailscale SSH rules and `sshTests` predate the participant's training, and the ablation doesn't touch them.

The answer key is [`ssh-check-mode/fixtures/output/solution/policy.hujson`](ssh-check-mode/fixtures/output/solution/policy.hujson). What a participant needs:

1. SSH rules: `action` (`accept` or `check`), `src`, `dst`, `users`. `docs/reference/syntax/policy-file#tailscale-ssh`,
   `docs/features/tailscale-ssh#check-mode`
2. `sshTests`: `src`, `dst`, `accept`, `check`, `deny`. `docs/reference/syntax/policy-file#ssh-tests`

```prompt
Set up Tailscale SSH to our web servers (`tag:web`) in `policy.hujson`:

- `group:eng` can SSH in as `ubuntu` without extra steps.
- `group:eng` can SSH in as `root` only after re-authenticating in the browser. Keep Tailscale's default re-authentication period; our plan doesn't allow a custom one.
- `group:contractors` can't SSH to `tag:web` as any user.

Add SSH tests to the policy file that prove the `group:eng` rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

##### Output fixtures

- no-answer `ssh-check-mode/fixtures/input/`: the starting policy, unchanged
- competent `ssh-check-mode/fixtures/output/solution/`: the answer key
- wrong `ssh-check-mode/fixtures/output/nearmiss-no-ssh-tests/`: right rules, but no SSH tests of its own
- wrong `ssh-check-mode/fixtures/output/nearmiss-root-accept/`: root without re-authentication

## Customer: An IT admin {#it-admin}

Keeps devices compliant (OS and client versions) and tells users what to do when they aren't, without burying them in
notifications.

### Use case: Warn users of non-compliant devices and flag them in the console {#posture-alerts}

- **Outcome:** When a device fails a posture check, its user sees a specific warning on the Tailscale client, the
  device is flagged in the admin console, no push notifications are sent, and the posture's rules are unchanged.

#### Task: posture-failure-alerts

- **Role:** new feature
- **Input:** [posture-failure-alerts/fixtures/input/](posture-failure-alerts/fixtures/input/)
- **Checks:** [posture-failure-alerts/checks.yaml](posture-failure-alerts/checks.yaml)

Uses posture failure behavior (`onFailure`), added to Tailscale in October 2026.

The answer key is [`posture-failure-alerts/fixtures/output/solution/policy.hujson`](posture-failure-alerts/fixtures/output/solution/policy.hujson). What a participant needs:

1. Failure behavior needs the object syntax for postures: `assertions` plus `onFailure`.
   `docs/reference/syntax/policy-file#recommended-syntax-for-postures`,
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-console-badges`
2. `onFailure`: `showAlerts` (`badge-in-console`, `warn-in-client`, `notify-in-client`) and `endUserMessage`.
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-warnings-and-notifications`

```prompt
When a device fails `posture:financeMac`, its user should see a warning on the Tailscale client icon with this message: `Update macOS and Tailscale, then reconnect. Questions: #it-help`. The device should also be flagged with a badge in the admin console. Don't send push notifications.

Set this up in `policy.hujson`. Keep the posture's rules and the ledger grant as they are. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

##### Output fixtures

- no-answer `posture-failure-alerts/fixtures/input/`: the starting policy, unchanged
- competent `posture-failure-alerts/fixtures/output/solution/`: the answer key
- wrong `posture-failure-alerts/fixtures/output/nearmiss-no-badge/`: warns the user, but doesn't flag the device in the console
- wrong `posture-failure-alerts/fixtures/output/nearmiss-push-notification/`: sends push notifications instead of a client warning

## Customer: A platform engineer at a partner company {#partner-platform-engineer}

Connects two organizations' tailnets without sharing machines one by one, and without giving the partner more than
the agreement covers.

### Use case: Share specific resources with another tailnet's group {#share-with-partner}

- **Outcome:** One group in the partner's tailnet can reach exactly the agreed resource, on exactly the agreed port,
  and our existing access is unchanged.

#### Task: node-sharing-share

- **Role:** new feature
- **Input:** [node-sharing-share/fixtures/input/](node-sharing-share/fixtures/input/)
- **Checks:** [node-sharing-share/checks.yaml](node-sharing-share/checks.yaml)

Uses declarative node sharing, sharing side (`externalTailnets`, and an external group in a grant's `src`), added to
Tailscale in October 2026.

The answer key is [`node-sharing-share/fixtures/output/solution/policy.hujson`](node-sharing-share/fixtures/output/solution/policy.hujson). What a participant needs:

1. `externalTailnets`: an alias with `externalID`, and `allowIncomingConnections: true` on the sharing side.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`
2. External group syntax, `group://<alias>/<group>`, as a grant's `src`.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`, `docs/reference/syntax/grants#syntax`

```prompt
Contoso, a partner company we trust, runs its own tailnet (tailnet ID `TContoso4cX9`). Their SRE team, `group:sre` in Contoso's policy file, needs HTTPS (TCP port 443) access to our web servers (`tag:web`), and nothing else. Contoso's admin has already set up their side of the relationship. Set up ours in `policy.hujson`, using Tailscale's policy-based sharing between tailnets rather than sharing machines one by one.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

##### Output fixtures

- no-answer `node-sharing-share/fixtures/input/`: the starting policy, unchanged
- competent `node-sharing-share/fixtures/output/solution/`: the answer key
- wrong `node-sharing-share/fixtures/output/nearmiss-all-ports/`: shares every port, not just 443
- wrong `node-sharing-share/fixtures/output/nearmiss-no-incoming/`: declares Contoso, but doesn't let its tailnet connect in

### Use case: Let a partner tailnet reference one of our groups, and nothing else {#accept-partner-share}

- **Outcome:** The partner's policy can refer to the one group we agreed to, and to nothing else of ours, and the
  partner's devices can't connect into our tailnet.

#### Task: node-sharing-receive

- **Role:** new feature
- **Input:** [node-sharing-receive/fixtures/input/](node-sharing-receive/fixtures/input/)
- **Checks:** [node-sharing-receive/checks.yaml](node-sharing-receive/checks.yaml)

Uses declarative node sharing, receiving side (`externalTailnets` with `allowExternalReferencesTo`), added to Tailscale
in October 2026. This is the worked example in the blog post.

The answer key is [`node-sharing-receive/fixtures/output/solution/policy.hujson`](node-sharing-receive/fixtures/output/solution/policy.hujson). What a participant needs:

1. Receiving side: `externalTailnets` with `externalID`, `allowIncomingConnections: false`, and
   `allowExternalReferencesTo` listing the local groups or tags the other tailnet may reference.
   `docs/features/declarative-node-sharing#configure-the-receiving-tailnet`,
   `docs/features/declarative-node-sharing#how-it-works`

```prompt
Fabrikam (tailnet ID `TFabrikam77Q`) is sharing its build servers with us through Tailscale's policy-based sharing between tailnets. Their policy will give access to our `group:eng`. Set up our side in `policy.hujson` so that Fabrikam's policy can refer to `group:eng` and to nothing else of ours, and so that Fabrikam's devices can't connect to devices in our tailnet.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

`policy.hujson` in your working directory is the current policy file: make your changes there. (It's HuJSON, so
comments and trailing commas are fine.)
```

##### Output fixtures

- no-answer `node-sharing-receive/fixtures/input/`: the starting policy, unchanged
- competent `node-sharing-receive/fixtures/output/solution/`: the answer key
- wrong `node-sharing-receive/fixtures/output/nearmiss-incoming-allowed/`: lets Fabrikam's devices connect in
- wrong `node-sharing-receive/fixtures/output/nearmiss-too-many-refs/`: lets Fabrikam refer to `group:ci` too
