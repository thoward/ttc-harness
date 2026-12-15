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
condition — a working directory containing only the documentation, with Read/Grep/Glob/Write and
nothing else: no internet, no Bash, no product source. If it can't determine something from the
docs, it's instructed to write its question to `question.txt` and stop, rather than guess.

A **proctor** (`harness/proctor.py`) answers those questions as a real expert would: its own
knowledge, open web search, read access to source where applicable. It never sees the task's
answer key. Every question routed through it is one **ILF** event.

Once the reader produces an answer, an automated **checker** (`check.py`) grades it — not "did it
produce valid-looking output," but "does it actually satisfy the requirement."

**TTC** is the reader's wall-clock time, with the pass/fail check as the binary gate. **ILF** is the
proctor round-trip count. Run the same task twice against two docs conditions — one with a gap, one
without — and the delta is that gap's measured effect on both.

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
python3 harness/run_study.py --product tailscale-grants --task restrict-via-relay --condition full
python3 harness/run_study.py --product tailscale-grants --task restrict-via-relay --condition degraded
```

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
  ablate.py        — produces docs/degraded/ from docs/full/ by mechanical removal only, per a
                     task's ablation.json
  _rsc_extract.py  — the actual page-content extractor sync_docs.py uses (parses a Next.js page's
                     server-rendered React element tree; no LLM involved, nothing paraphrased)
products/
  <product>/
    product.md   — customers -> use cases -> outcomes, per the 2018 post's chain
    docs/
      full/          — real doc content synced verbatim via sync_docs.py (never hand-written)
      <condition>/   — e.g. degraded/, produced from full/ via ablate.py. Every condition is real,
                       unmodified doc content — never narrate the experiment inside a docs file.
                       The reader sees exactly what a real user would see; it must never be able
                       to tell it's in a study.
    tasks/
      <task>/
        task.md            — what the reader sees
        check.py           — automated, deterministic grading of the reader's answer
        NOTES.md           — the answer key / oracle notes (not shown to the reader or the proctor)
        proctor_prompt.md  — what the proctor is told it's an expert in, for this task. Required
                             per task (not per product) so the harness stays product-agnostic;
                             a missing file falls back to a generic prompt with a loud warning.
        ablation.json      — declares how docs/degraded/ is mechanically produced from docs/full/
                             for this task (see ablate.py)
results/
  <run-id>.json  — one real, recorded run's full data
```

## Honest limitations

- `check.py` here is an **offline checker against documented semantics**, not Tailscale's own
  `policy-validate` API against a live tailnet. That's a real difference in evidence quality — see
  the blog post's "Limits" section. A live check would need an API key and network access for the
  checker (never the reader).
- Sample sizes in the committed `results/` are small — one or a few runs per condition. Treat
  everything here as illustrative of the method, not as a large-scale study. Repeat runs yourself
  before trusting any specific number.
- The proctor can be wrong. One of the committed results shows exactly that: a proctor answer that
  correctly confirmed a syntax field existed, but introduced an unrelated, incorrect requirement
  that stalled the reader. That's not a harness bug — it's the harness faithfully recording what
  happens when the "expert" available to a reader is imperfect, same as a real one would be.

## License

MIT. See [LICENSE](LICENSE).
