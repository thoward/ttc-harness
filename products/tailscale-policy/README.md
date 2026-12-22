# The Tailscale policy study

[`product.md`](product.md) describes the product, its customers, their use cases and the tasks; ttc reads it. This
file is about the study itself: why it's built this way, and how. It's the study from
["Docs That Work for Agents (And How to Prove It)"](https://thoward37.me/blog/articles/docs-that-work-for-agents-(and-how-to-prove-it)/), following the chain from
["Functional Documentation Testing"](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018):
a product has customers; each has use cases; each use case produces an outcome; and each outcome has tasks whose checks
prove whether it happened. Run `ttc show --product tailscale-policy` to see what ttc parsed.

In every task the participant edits a policy file, and every task's checks send the result to Tailscale's real
validate API, the same check the admin console runs when you save a policy.

## Roles

- **New feature** tasks use policy-file syntax Tailscale shipped in October 2026, after the participant model's
  training cutoff. The participant can only learn it from the docs, so these tasks measure the docs.
- **Control** tasks use older syntax the participant may already know, and that the ablation doesn't touch. If a
  control moves between docsets, something other than the docs changed.

## Docsets

Each docset is a directory under `docsets/`, named for the date its docs were fetched, so results say which docs they
came from. How one is produced is outside ttc: this study's are made by the tools in `tools/`, and
[CONTRIBUTING.md](../../CONTRIBUTING.md#the-tailscale-example) explains how to remake them.

- **`2026-12-16`** was made by this study's own mirror tool, which `ttc mirror` replaced; it differs only in also
  saving the docs root page as `index.md`. It isn't committed, since it's Tailscale's content.
  `docsets/2026-12-16/.mirrored` records the fetch, and the participant never sees it.
- **`2026-12-16-ablated`** is one realistic regression: the docs lag a launch, as if the syntax for October 2026's
  features hadn't been written up yet. It's local only: never published, never presented as Tailscale's documentation.
- **`none`** measures what the participant already knows.

## Proctor

The proctor stands in for the expert a user would actually ask: an engineer, a peer, a support person. It isn't
limited to the docs: it uses its own knowledge and the open web, including Tailscale's live docs. It never sees
`product.md`, so it never sees the checks. Every question it answers is one ILF.

## Checks

Every task's checks begin and end the same way, with two shared files. [`checks/policy-edited.yaml`](checks/policy-edited.yaml):
the participant changed something, and `policy.hujson` is still a policy file. [`checks/tailscale-accepts.yaml`](checks/tailscale-accepts.yaml):
Tailscale's real validate API accepts the policy, with the task's hidden tests added. In between, each task checks what
the API can't see.

## Tasks

### grants-from-acls

Grants and `ip` port selectors predate the participant's training, and the ablation doesn't touch them.

What a participant needs:

1. Grants: `src`, `dst`, `ip`; every property is an array; accept is implied. `docs/reference/syntax/grants#syntax`
2. `ip` selectors: a bare port means TCP, UDP and ICMP; `tcp:443` is TCP only.
   `docs/reference/syntax/grants#network-layer-capabilities`

### ssh-check-mode

Tailscale SSH rules and `sshTests` predate the participant's training, and the ablation doesn't touch them.

What a participant needs:

1. SSH rules: `action` (`accept` or `check`), `src`, `dst`, `users`. `docs/reference/syntax/policy-file#tailscale-ssh`,
   `docs/features/tailscale-ssh#check-mode`
2. `sshTests`: `src`, `dst`, `accept`, `check`, `deny`. `docs/reference/syntax/policy-file#ssh-tests`

### posture-failure-alerts

Uses posture failure behavior (`onFailure`), added to Tailscale in October 2026.

What a participant needs:

1. Failure behavior needs the object syntax for postures: `assertions` plus `onFailure`.
   `docs/reference/syntax/policy-file#recommended-syntax-for-postures`,
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-console-badges`
2. `onFailure`: `showAlerts` (`badge-in-console`, `warn-in-client`, `notify-in-client`) and `endUserMessage`.
   `docs/features/device-posture/monitoring-postures#policy-file-syntax-for-warnings-and-notifications`

### node-sharing-share

Uses declarative node sharing, sharing side (`externalTailnets`, and an external group in a grant's `src`), added to
Tailscale in October 2026.

What a participant needs:

1. `externalTailnets`: an alias with `externalID`, and `allowIncomingConnections: true` on the sharing side.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`
2. External group syntax, `group://<alias>/<group>`, as a grant's `src`.
   `docs/features/declarative-node-sharing#configure-the-sharing-tailnet`, `docs/reference/syntax/grants#syntax`

### node-sharing-receive

Uses declarative node sharing, receiving side (`externalTailnets` with `allowExternalReferencesTo`), added to Tailscale
in October 2026. This is the worked example in the blog post.

What a participant needs:

1. Receiving side: `externalTailnets` with `externalID`, `allowIncomingConnections: false`, and
   `allowExternalReferencesTo` listing the local groups or tags the other tailnet may reference.
   `docs/features/declarative-node-sharing#configure-the-receiving-tailnet`,
   `docs/features/declarative-node-sharing#how-it-works`
