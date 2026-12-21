# Product: Tailscale tailnet policy files

This document is the study. It follows the chain from
["Functional Documentation Testing"](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018):
a product has **customers**; each has **use cases**; each use case produces an **outcome**; and each outcome has
**tasks** whose **checks** prove whether it happened. Everything `ttc` runs is declared here: the prompts the reader is
given, the checks that grade it, and the fixtures that prove those checks work. The prose is for people; `ttc` reads the
headings, the labelled bullets and the labelled code blocks. Run `ttc show --product tailscale-policy` to see what it
parsed.

The product surface is Tailscale's [tailnet policy file](https://tailscale.com/docs/features/tailnet-policy-file), which
controls who can reach what on a tailnet. Every answer is a complete policy file, and every check sends it to Tailscale's
real validate API, the same check the admin console runs when you save a policy.

Two kinds of task:

- **New feature** tasks use policy-file syntax Tailscale shipped in October 2026, after the reader model's training
  cutoff. The reader can only learn it from the docs, so these tasks measure the docs.
- **Control** tasks use older syntax the reader may already know, and that the ablation doesn't touch. If a
  control moves between docsets, something other than the docs changed.

## Docsets

Each docset is a directory under `docsets/`. How one is produced is outside `ttc`: this product's are made by the tools
in `tools/` (see the README).

A docset is named for the date its docs were fetched, so a study's results say which docs they came from.

- **2026-12-16**: Tailscale's published docs as of 16 December 2026, every page under https://tailscale.com/docs/ as
  the Markdown twin Tailscale publishes for agents. Made by `tools/mirror`; not committed, since it's Tailscale's
  content. `docsets/2026-12-16/.mirrored` records the fetch, and the reader never sees it.
- **2026-12-16-ablated**: `2026-12-16`, with one realistic regression: the policy-file syntax for October 2026's posture failure behavior
  and declarative node sharing is removed, as if the docs lagged the launch. Every feature is still described, and its
  admin-console steps are still there. Made from `2026-12-16` by `tools/ablate`, per `tools/ablate/ablation.json`. Local only:
  never published, never presented as Tailscale's documentation.
- **none**: no docs at all. Measures what the reader already knows.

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

## Check base: tailscale-validate

Every task's check extends this one. The answer must parse as HuJSON (JSON with comments and trailing commas) and be a
policy object. Then the task's own rules run, its hidden tests are appended, and the result goes to Tailscale's
[validate API](https://tailscale.com/api#tag/policyfile/POST/tailnet/{tailnet}/acl/validate), which parses the policy and
runs its `tests` and `sshTests`. It never changes the tailnet's policy, and the policy is hypothetical (made-up groups and
tags), so a key for any tailnet works. Set it as `TAILSCALE_API_KEY`.

- **Parse:** hujson
- **Pass message:** Tailscale accepted the policy and its hidden tests pass

```rule fail="the answer is not a policy file (a single JSON object)"
type(answer) == "map"
```

Tailscale answers 200 with an empty body, or with a `message` and `data` describing what's wrong.

```http
{
  "method": "POST",
  "url": "https://api.tailscale.com/api/v2/tailnet/-/acl/validate",
  "headers": {"Authorization": "Bearer ${TAILSCALE_API_KEY}"},
  "pass": "status == 200 && (body?.message ?? '') == '' && len(body?.data ?? []) == 0",
  "fail": "Tailscale rejected the policy"
}
```

## Customer: A network/security engineer {#security-engineer}

Maintains a company's tailnet policy file as the team, its devices and its partners grow. Cares that access is exactly
what was intended: nothing widened by accident, nothing silently dropped.

### Use case: Move a legacy `acls` policy to grants without widening anyone's access {#migrate-to-grants}

- **Outcome:** The policy uses grants only, and every group reaches exactly what it did before, on exactly the same
  protocols and ports.

#### Task: grants-from-acls

- **Role:** control
- **Workspace:** `fixtures/grants-from-acls/workspace/`
- **Answer:** `answer.json`

Grants and `ip` port selectors predate the reader's training, and the ablation doesn't touch them.

The answer key is `fixtures/grants-from-acls/solution.hujson`. What a reader needs:

1. Grants: `src`, `dst`, `ip`; every property is an array; accept is implied. `docs/reference/syntax/grants#syntax`
2. `ip` selectors: a bare port means TCP, UDP and ICMP; `tcp:443` is TCP only.
   `docs/reference/syntax/grants#network-layer-capabilities`

```prompt
Our tailnet policy (`policy.hujson`) still uses the legacy `acls` section, and it lets the CI bot reach everything on our staging servers. Rewrite access control as grants, with no `acls` section left:

- `group:ci` can reach devices tagged `tag:staging` on TCP port 443 only.
- `group:eng` can reach `tag:staging` on TCP ports 22 and 443, and nothing else there.
- Nobody else gets access to `tag:staging`.

Keep the groups and tag owners as they are. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
```

##### Check

- **Extends:** tailscale-validate

```rule fail="the policy still has an 'acls' section"
!("acls" in answer)
```

```rule fail="the policy has no 'grants' section"
len(answer.grants ?? []) > 0
```

The hidden tests probe the exact ports and protocols, including UDP 443, which a bare `443` selector would allow.

```append tests
[
  {"src": "group:ci", "proto": "tcp", "accept": ["tag:staging:443"], "deny": ["tag:staging:22", "tag:staging:80"]},
  {"src": "group:ci", "proto": "udp", "deny": ["tag:staging:443"]},
  {"src": "group:eng", "proto": "tcp", "accept": ["tag:staging:22", "tag:staging:443"], "deny": ["tag:staging:80"]},
  {"src": "group:ops", "deny": ["tag:staging:443", "tag:staging:22"]}
]
```

##### Fixtures

- fail `fixtures/grants-from-acls/workspace/policy.hujson`: the starting policy
- pass `fixtures/grants-from-acls/solution.hujson`: the answer key
- fail `fixtures/grants-from-acls/nearmiss-acls-kept.hujson`: right access, but still written as `acls`
- fail `fixtures/grants-from-acls/nearmiss-port-no-proto.hujson`: `443` instead of `tcp:443`, which also allows UDP

### Use case: Set up Tailscale SSH with re-authentication for privileged users {#ssh-reauth}

- **Outcome:** Engineers can SSH to servers as an ordinary user directly and as root only after re-authenticating;
  contractors can't SSH in at all; and the policy's own SSH tests prove it.

#### Task: ssh-check-mode

- **Role:** control
- **Workspace:** `fixtures/ssh-check-mode/workspace/`
- **Answer:** `answer.json`

Tailscale SSH rules and `sshTests` predate the reader's training, and the ablation doesn't touch them.

The answer key is `fixtures/ssh-check-mode/solution.hujson`. What a reader needs:

1. SSH rules: `action` (`accept` or `check`), `src`, `dst`, `users`. `docs/reference/syntax/policy-file#tailscale-ssh`,
   `docs/features/tailscale-ssh#check-mode`
2. `sshTests`: `src`, `dst`, `accept`, `check`, `deny`. `docs/reference/syntax/policy-file#ssh-tests`

```prompt
Set up Tailscale SSH to our web servers (`tag:web`) in `policy.hujson`:

- `group:eng` can SSH in as `ubuntu` without extra steps.
- `group:eng` can SSH in as `root` only after re-authenticating in the browser. Keep Tailscale's default re-authentication period; our plan doesn't allow a custom one.
- `group:contractors` can't SSH to `tag:web` as any user.

Add SSH tests to the policy file that prove the `group:eng` rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
```

##### Check

- **Extends:** tailscale-validate

```rule fail="the policy has no 'sshTests' section"
len(answer.sshTests ?? []) > 0
```

```append sshTests
[
  {"src": "group:eng", "dst": ["tag:web"], "accept": ["ubuntu"], "check": ["root"]},
  {"src": "group:contractors", "dst": ["tag:web"], "deny": ["ubuntu", "root"]}
]
```

##### Fixtures

- fail `fixtures/ssh-check-mode/workspace/policy.hujson`: the starting policy
- pass `fixtures/ssh-check-mode/solution.hujson`: the answer key
- fail `fixtures/ssh-check-mode/nearmiss-no-ssh-tests.hujson`: right rules, but no SSH tests of its own
- fail `fixtures/ssh-check-mode/nearmiss-root-accept.hujson`: root without re-authentication

## Customer: An IT admin {#it-admin}

Keeps devices compliant (OS and client versions) and tells users what to do when they aren't, without burying them in
notifications.

### Use case: Warn users of non-compliant devices and flag them in the console {#posture-alerts}

- **Outcome:** When a device fails a posture check, its user sees a specific warning on the Tailscale client, the
  device is flagged in the admin console, no push notifications are sent, and the posture's rules are unchanged.

#### Task: posture-failure-alerts

- **Role:** new feature
- **Workspace:** `fixtures/posture-failure-alerts/workspace/`
- **Answer:** `answer.json`

Uses posture failure behavior (`onFailure`), added to Tailscale in October 2026.

The answer key is `fixtures/posture-failure-alerts/solution.hujson`. What a reader needs:

1. Failure behavior needs the object syntax for postures: `assertions` plus `onFailure`.
   `docs/reference/syntax/policy-file#recommended-syntax-for-postures`,
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-console-badges`
2. `onFailure`: `showAlerts` (`badge-in-console`, `warn-in-client`, `notify-in-client`) and `endUserMessage`.
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-warnings-and-notifications`

```prompt
When a device fails `posture:financeMac`, its user should see a warning on the Tailscale client icon with this message: `Update macOS and Tailscale, then reconnect. Questions: #it-help`. The device should also be flagged with a badge in the admin console. Don't send push notifications.

Set this up in `policy.hujson`. Keep the posture's rules and the ledger grant as they are. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
```

##### Check

- **Extends:** tailscale-validate

Tailscale's API accepts a posture with no failure behavior at all, so these rules check what it can't. They run in
order and stop at the first failure, so later rules can rely on earlier ones (here, that the posture is an object).

```let posture
(answer.postures ?? {})["posture:financeMac"]
```

```rule fail="the policy has no 'postures' section"
len(answer.postures ?? {}) > 0
```

```rule fail="posture:financeMac is not in the object syntax, so it can't have failure behavior"
type(posture) == "map"
```

```rule fail="posture:financeMac's assertions changed"
sort(posture.assertions ?? []) == ["node:os == 'macos'", "node:tsVersion >= '1.80'"]
```

```rule fail="posture:financeMac's alerts are {{ posture.onFailure?.showAlerts }}, not a client warning and a console badge only"
sort(posture.onFailure?.showAlerts ?? []) == ["badge-in-console", "warn-in-client"]
```

```rule fail="posture:financeMac's message to the user is not the one asked for"
trim(posture.onFailure?.endUserMessage ?? "") == "Update macOS and Tailscale, then reconnect. Questions: #it-help"
```

The hidden tests confirm the posture still gates the ledger: a compliant Mac gets in; Windows, an old client, or the
wrong group doesn't.

```append tests
[
  {"src": "group:finance", "proto": "tcp", "srcPostureAttrs": {"node:os": "macos", "node:tsVersion": "1.82.1"},
   "accept": ["tag:ledger:443"], "deny": ["tag:ledger:22"]},
  {"src": "group:finance", "proto": "tcp", "srcPostureAttrs": {"node:os": "windows", "node:tsVersion": "1.82.1"},
   "deny": ["tag:ledger:443"]},
  {"src": "group:finance", "proto": "tcp", "srcPostureAttrs": {"node:os": "macos", "node:tsVersion": "1.70.0"},
   "deny": ["tag:ledger:443"]},
  {"src": "group:eng", "proto": "tcp", "srcPostureAttrs": {"node:os": "macos", "node:tsVersion": "1.82.1"},
   "deny": ["tag:ledger:443"]}
]
```

##### Fixtures

- fail `fixtures/posture-failure-alerts/workspace/policy.hujson`: the starting policy
- pass `fixtures/posture-failure-alerts/solution.hujson`: the answer key
- fail `fixtures/posture-failure-alerts/nearmiss-no-badge.hujson`: warns the user, but doesn't flag the device in the console
- fail `fixtures/posture-failure-alerts/nearmiss-push-notification.hujson`: sends push notifications instead of a client warning

## Customer: A platform engineer at a partner company {#partner-platform-engineer}

Connects two organizations' tailnets without sharing machines one by one, and without giving the partner more than
the agreement covers.

### Use case: Share specific resources with another tailnet's group {#share-with-partner}

- **Outcome:** One group in the partner's tailnet can reach exactly the agreed resource, on exactly the agreed port,
  and our existing access is unchanged.

#### Task: node-sharing-share

- **Role:** new feature
- **Workspace:** `fixtures/node-sharing-share/workspace/`
- **Answer:** `answer.json`

Uses declarative node sharing, sharing side (`externalTailnets`, and an external group in a grant's `src`), added to
Tailscale in October 2026.

The answer key is `fixtures/node-sharing-share/solution.hujson`. What a reader needs:

1. `externalTailnets`: an alias with `externalID`, and `allowIncomingConnections: true` on the sharing side.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`
2. External group syntax, `group://<alias>/<group>`, as a grant's `src`.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`, `docs/reference/syntax/grants#syntax`

```prompt
Contoso, a partner company we trust, runs its own tailnet (tailnet ID `TContoso4cX9`). Their SRE team, `group:sre` in Contoso's policy file, needs HTTPS (TCP port 443) access to our web servers (`tag:web`), and nothing else. Contoso's admin has already set up their side of the relationship. Set up ours in `policy.hujson`, using Tailscale's policy-based sharing between tailnets rather than sharing machines one by one.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
```

##### Check

- **Extends:** tailscale-validate

Tailscale's API has no way to test access from another tailnet's group, so these rules check the sharing itself.

```let ext
answer.externalTailnets ?? {}
```

```let contoso
filter(keys(ext), {ext[#]?.externalID == "TContoso4cX9"})
```

```let grants
answer.grants ?? []
```

```let external
filter(grants, {any(#.src ?? [], {# contains "://"})})
```

```rule fail="no external tailnet with Contoso's tailnet ID"
len(contoso) == 1
```

```rule fail="Contoso's tailnet may not connect in: allowIncomingConnections is not true"
ext[contoso[0]].allowIncomingConnections == true
```

```rule fail="{{ len(external) }} grants for external sources; expected one"
len(external) == 1
```

```rule fail="the grant for Contoso is {{ external[0] }}, not their sre group to tag:web on TCP 443 only"
external[0].src == ["group://" + contoso[0] + "/sre"] && external[0].dst == ["tag:web"] && external[0].ip == ["tcp:443"]
```

```rule fail="the existing grants were changed"
any(grants, {#.src == ["group:ci"]}) && any(grants, {#.src == ["group:eng"]})
```

```append tests
[
  {"src": "group:ci", "proto": "tcp", "accept": ["tag:staging:443"], "deny": ["tag:staging:22"]},
  {"src": "group:eng", "proto": "tcp", "accept": ["tag:staging:22", "tag:staging:443"]}
]
```

##### Fixtures

- fail `fixtures/node-sharing-share/workspace/policy.hujson`: the starting policy
- pass `fixtures/node-sharing-share/solution.hujson`: the answer key
- fail `fixtures/node-sharing-share/nearmiss-all-ports.hujson`: shares every port, not just 443
- fail `fixtures/node-sharing-share/nearmiss-no-incoming.hujson`: declares Contoso, but doesn't let its tailnet connect in

### Use case: Let a partner tailnet reference one of our groups, and nothing else {#accept-partner-share}

- **Outcome:** The partner's policy can refer to the one group we agreed to, and to nothing else of ours, and the
  partner's devices can't connect into our tailnet.

#### Task: node-sharing-receive

- **Role:** new feature
- **Workspace:** `fixtures/node-sharing-receive/workspace/`
- **Answer:** `answer.json`

Uses declarative node sharing, receiving side (`externalTailnets` with `allowExternalReferencesTo`), added to Tailscale
in October 2026. This is the worked example in the blog post.

The answer key is `fixtures/node-sharing-receive/solution.hujson`. What a reader needs:

1. Receiving side: `externalTailnets` with `externalID`, `allowIncomingConnections: false`, and
   `allowExternalReferencesTo` listing the local groups or tags the other tailnet may reference.
   `docs/features/declarative-node-sharing#configure-the-receiving-tailnet`,
   `docs/features/declarative-node-sharing#how-it-works`

```prompt
Fabrikam (tailnet ID `TFabrikam77Q`) is sharing its build servers with us through Tailscale's policy-based sharing between tailnets. Their policy will give access to our `group:eng`. Set up our side in `policy.hujson` so that Fabrikam's policy can refer to `group:eng` and to nothing else of ours, and so that Fabrikam's devices can't connect to devices in our tailnet.

Keep the existing access rules. The policy must be accepted by Tailscale as-is.

**Your answer:** `policy.hujson` in your working directory is the current policy file. Write the complete
updated policy file to `answer.json`. (It's HuJSON, so comments and trailing commas are fine.)
```

##### Check

- **Extends:** tailscale-validate

Tailscale's API accepts a receiving-side entry with no allowlist at all, so these rules check what it can't.

```let ext
answer.externalTailnets ?? {}
```

```let fabrikam
filter(keys(ext), {ext[#]?.externalID == "TFabrikam77Q"})
```

```rule fail="no external tailnet with Fabrikam's tailnet ID"
len(fabrikam) == 1
```

```rule fail="Fabrikam's devices could connect into this tailnet: allowIncomingConnections is true"
!("allowIncomingConnections" in ext[fabrikam[0]]) || ext[fabrikam[0]].allowIncomingConnections == false
```

```rule fail="Fabrikam may refer to {{ ext[fabrikam[0]].allowExternalReferencesTo }}, not group:eng only"
ext[fabrikam[0]].allowExternalReferencesTo == ["group:eng"]
```

```rule fail="this tailnet grants access to an external group or tag, which this task didn't ask for"
none(answer.grants ?? [], {any(#.src ?? [], {# contains "://"})})
```

```append tests
[
  {"src": "group:ci", "proto": "tcp", "accept": ["tag:staging:443"], "deny": ["tag:staging:22"]},
  {"src": "group:eng", "proto": "tcp", "accept": ["tag:staging:22", "tag:staging:443"]}
]
```

##### Fixtures

- fail `fixtures/node-sharing-receive/workspace/policy.hujson`: the starting policy
- pass `fixtures/node-sharing-receive/solution.hujson`: the answer key
- fail `fixtures/node-sharing-receive/nearmiss-incoming-allowed.hujson`: lets Fabrikam's devices connect in
- fail `fixtures/node-sharing-receive/nearmiss-too-many-refs.hujson`: lets Fabrikam refer to `group:ci` too
