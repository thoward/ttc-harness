# ttc-harness

A minimal, working reference implementation of **Time to Competency (TTC)** and **Independent
Learning Factor (ILF)** — metrics for measuring whether documentation actually works for a reader,
agent or human, rather than just whether it's well-formed.

This accompanies two posts on [thoward37.me](https://thoward37.me):

- [Functional Documentation Testing](https://thoward37.me/blog/articles/functional-documentation-testing/) (2018) — where TTC and ILF came from.
- [Docs That Work for Agents (And How to Prove It)](https://thoward37.me/blog/articles/docs-that-work-for-agents-(and-how-to-prove-it)/) (2026) — extending the same idea to agent readers, and the post this repo's results are reported in.

It's vendor-neutral and standalone: no dependency on any particular search/retrieval product. The
only requirements are Python 3.10+ (standard library only) and the [Claude Code
CLI](https://claude.com/claude-code) (`claude`), logged in, on your `PATH` — that's it.

## The idea, briefly

A **product** has customers, each with use cases, each with a concrete outcome the documentation is
supposed to produce, each with a **task** that validates whether that outcome actually happened.
(See [`products/tailscale-grants/product.md`](products/tailscale-grants/product.md) for a worked
example of that chain.)

For a given task, a **reader** (here, an agent run via `claude -p`) is sandboxed to a **docs**
condition — a fresh temp directory outside this repo, containing only the documentation, the task,
and any files the task starts from, with Read/Grep/Glob/Write and nothing else: no internet, no
Bash, no MCP servers, no product source, and no reads outside that directory. If it can't determine something from the
docs, it's instructed to write its question to `question.txt` and stop, rather than guess.

A **proctor** (`harness/proctor.py`) answers those questions as a real expert would: its own
knowledge, open web search, read access to source where applicable. It never sees the task's
answer key. Every question routed through it is one **ILF** event.

Once the reader produces an answer, an automated **checker** (`check.py`) grades it — not "did it
produce valid-looking output," but "does it actually satisfy the requirement."

**TTC** is the reader's wall-clock time, with the pass/fail check as the binary gate. **ILF** is the
proctor round-trip count. Run the same task twice against two docs conditions — one with a gap, one
without — and the delta is that gap's measured effect on both.

## The blog post's study: Tailscale policy files

[`products/tailscale-policy/`](products/tailscale-policy/) is the worked example in the blog post,
and every number in the post comes from it. Five tasks, each a change to a real-looking tailnet
policy file, graded by Tailscale's real validate API (see
[`product.md`](products/tailscale-policy/product.md)). Three use features Tailscale shipped after
the reader model's training cutoff, so the reader can only learn them from the docs; two are
controls. Each runs against Tailscale's real published docs and against a local copy with one
realistic regression: the policy-file syntax for the new features is gone, as if the docs lagged
the launch.

To reproduce it (needs `claude`, and `TAILSCALE_API_KEY` for a tailnet you control; the validate
API never changes your tailnet's policy):

```sh
# 1. Mirror Tailscale's published docs (every /docs/ page's Markdown twin; ~6 minutes)
python3 harness/mirror_docs.py --product tailscale-policy \
  --sitemap https://tailscale.com/sitemap.xml --prefix https://tailscale.com/docs/

# 2. Make the regressed copy (fails loudly if the docs changed under the declared edits)
python3 harness/ablate.py --product tailscale-policy --condition regressed

# 3. Prove the checks work: each solution passes; each starting policy and near miss fails
python3 harness/test_checks.py --product tailscale-policy

# 4. Run the study: 5 tasks x 2 docs conditions x 3 repetitions
python3 harness/run_batch.py --product tailscale-policy \
  --tasks posture-failure-alerts,node-sharing-share,node-sharing-receive,grants-from-acls,ssh-check-mode \
  --conditions full,regressed --reps 3 --out results/tailscale-policy

# 5. Summarize
python3 harness/summarize.py results/tailscale-policy \
  --group new=posture-failure-alerts,node-sharing-share,node-sharing-receive \
  --group control=grants-from-acls,ssh-check-mode --runs node-sharing-receive
```

Docs change, so a rerun on a later mirror can differ. The committed results record the mirror
date, and every result file holds the run's full transcript: each tool call the reader made, and
each question it asked and the answer it got.

## Docs conditions: real and synced, not hand-written

The `full/` docs condition for a task should be synced verbatim from the real, currently-published
source, not reconstructed from memory — `harness/sync_docs.py` fetches a live page and
deterministically extracts its actual content (by walking the page's own server-rendered element
tree; no LLM summarization involved, so nothing is paraphrased or dropped):

```sh
python3 harness/sync_docs.py --product tailscale-grants \
  --url https://tailscale.com/docs/reference/syntax/grants --out grants.md
```

The `degraded/` condition is produced from that synced file by **mechanical removal only** —
never narration. `harness/ablate.py` reads a task's `ablation.json` (whole sections by heading,
and/or exact literal substrings) and fails loudly if a declared removal doesn't match the synced
docs exactly once, so it can't silently drift out of sync with upstream doc changes:

```sh
python3 harness/ablate.py --product tailscale-grants --task restrict-via-relay
```

A docs condition file must never contain anything describing the experiment itself (what's being
tested, which condition this is, etc.) — the reader has to encounter exactly what a real user
would encounter. `run_study.py` also strips any HTML comments (e.g. `sync_docs.py`'s own
provenance note) before the reader ever sees a docs file, belt-and-suspenders.

## Running it

```sh
python3 harness/run_study.py --product tailscale-grants --task self-access-only --condition full
python3 harness/run_study.py --product tailscale-grants --task self-access-only --condition degraded
```

(`self-access-only`'s `check.py` calls Tailscale's real API, so set `TAILSCALE_API_KEY` first —
scoped to `acl:read`, nothing more. `restrict-via-relay` uses an offline checker and needs no key;
see "Two tasks, two different kinds of checker" below for why they're built differently.)

Each run writes a full result (including the complete question/answer transcript with the proctor,
if any) to `results/<run-id>.json`, and prints a one-line summary. See
[`results/`](results/) for the actual runs behind the numbers reported in the blog post.

## Structure

```
harness/
  run_study.py     — orchestrator: sandboxes the reader, routes help requests to the proctor,
                     grades the result, computes TTC/ILF, writes the result JSON
  proctor.py       — the unrestricted expert proctor. Product-agnostic: it knows nothing about any
                     specific product. Its framing comes from each task's proctor_prompt.md.
  sync_docs.py     — fetches a live doc page and deterministically extracts its real content into
                     docs/full/
  mirror_docs.py   — mirrors a whole docs site (each page's published Markdown twin) into
                     docs/full/, so the reader has to find the right page among all of them
  run_batch.py     — runs every task x docs condition, repeated, into one results directory
  summarize.py     — the tables: competent runs, ILF, TTC, steps, docs read, per cell and group
  test_checks.py   — tests the tests: each check must fail the start and near misses, pass the
                     solution
  ablate.py        — produces a task's degraded/ docs from the product's shared full/ docs by
                     mechanical removal only, per that task's ablation.json; or, with
                     --condition, a whole product-level docs version per ablations/<name>.json
  _rsc_extract.py  — the actual page-content extractor sync_docs.py uses (parses a Next.js page's
                     server-rendered React element tree; no LLM involved, nothing paraphrased)
products/
  <product>/
    product.md   — customers -> use cases -> outcomes, per the 2018 post's chain
    docs/
      full/          — real doc content synced verbatim via sync_docs.py (never hand-written),
                       shared across every task in this product
    tasks/
      <task>/
        task.md            — what the reader sees
        check.py           — grades the reader's answer: either an offline checker against
                             documented semantics, or a live check against a real API, whichever
                             actually verifies this task's requirement (see "Two tasks, two
                             different kinds of checker" below — they're not interchangeable)
        NOTES.md           — the answer key / oracle notes (not shown to the reader or the proctor)
        proctor_prompt.md  — what the proctor is told it's an expert in, for this task. Required
                             per task (not per product) so the harness stays product-agnostic;
                             a missing file falls back to a generic prompt with a loud warning.
        ablation.json      — declares how this task's docs/degraded/ is mechanically produced
                             from the product's shared docs/full/ (see ablate.py)
        docs/degraded/     — this task's own ablated condition, produced by ablate.py. Task-
                             specific, not product-level: two tasks in the same product can ablate
                             different things from the same full/ docs. Every condition is real,
                             unmodified doc content — never narrate the experiment inside a docs
                             file. The reader must never be able to tell it's in a study.
results/
  <run-id>.json  — one real, recorded run's full data
```

## Two tasks, two different kinds of checker

`restrict-via-relay` uses an **offline checker against documented semantics** (`check.py` just
inspects the JSON shape), not Tailscale's real `policy-validate` API. That turned out not to be a
choice but a necessity: we verified live (see `results/`) that Tailscale's own `acl/validate` API
*can't* actually check this requirement. Its `tests` mechanism verifies reachability (accept/deny
to a dst:port), not *routing path* — a grant with `via` and an otherwise-identical one without it
validate as equally "correct," because `via` controls *how* traffic is routed, not *whether* it's
allowed, and `tests` has no notion of path. So real execution genuinely cannot verify this specific
requirement without actual connected, tagged devices and real routes — an API validate call isn't
enough. (It's still useful for something else: validating live caught a real mistake in this task's
own original design — see `restrict-via-relay/NOTES.md`.)

`self-access-only` was built after that discovery, specifically to find a requirement whose
correctness *is* a pure reachability question. Its `check.py` calls the real `acl/validate` API for
every run — genuine execution, not a JSON-shape guess. Verified directly (not just assumed): the
correct grant (`dst: ["autogroup:self"]`) and the plausible-wrong one (`dst: ["group:eng"]`)
validate identically for syntax, but the live API distinguishes them immediately once given `tests`
that probe actual reachability between two different users — the wrong one fails exactly where it
should (a user can reach another user's device when it shouldn't be able to).

## Honest limitations

- Sample sizes in the committed `results/` are small — one to three runs per condition. Treat
  everything here as illustrative of the method, not as a large-scale study. Repeat runs yourself
  before trusting any specific number.
- The proctor can be wrong, or just imperfectly specified for the grant syntax it's answering
  about — the `restrict-via-relay` results show a case where it introduced an extra, incorrect
  requirement. That's not a harness bug — it's the harness faithfully recording what happens when
  the "expert" available to a reader is imperfect, same as a real one would be.
- Across both tasks, this reader+methodology combination has consistently **failed closed** rather
  than silently producing a wrong answer when docs were missing — even once, when the proctor gave
  the *correct* answer, the reader still refused it because it couldn't verify the claim against
  its own declared source of truth (`docs/`). That's a real, repeated finding, not cherry-picked,
  but it's also n of a few — don't generalize it to "agents always fail closed" without more runs.

## License

MIT. See [LICENSE](LICENSE).
