# ttc-harness

`ttc` measures whether documentation works: whether a participant who has never seen a product, given
only its docs, reaches a verified outcome, how long and how much effort that takes, and how often
they need help.
The metrics are **Time to Competency (TTC)** and **Independent Learning Factor (ILF)**, from
[Functional Documentation Testing](https://thoward37.me/blog/articles/functional-documentation-testing/)
(2018). This tool applies them to agent participants, as described in
[Docs That Work for Agents (And How to Prove It)](https://thoward37.me/blog/articles/docs-that-work-for-agents-(and-how-to-prove-it)/)
(2026).

`ttc` is a single Go binary. The only other thing it needs is an agent to run the participant and the
proctor; today that's the [Claude Code CLI](https://claude.com/claude-code) (`claude`, logged in, on
your `PATH`). Agents sit behind a small interface (`internal/agent`), so another backend, such as
calling a model API directly, can be added without touching the rest.

## The idea

A **product** has **customers**. Each customer has **use cases**, each use case produces an
**outcome**, and each outcome has **tasks** whose **checks** prove whether it happened.

A **participant** can be a person or an agent, and the measures mean the same thing for both, so
studies of each can be compared. `ttc` runs agent participants. For one task, the participant works
in a sandbox: a fresh temporary directory outside this
repo holding the task, the files it starts from, and one **docset**, with tools to read, search and
write files there and nothing else: no shell, no web, no source code. When the docs don't answer
something, it asks a **proctor**, which plays the expert a real user would ask: it has its own
knowledge and the open web, but never sees the answer key. When it's done, it says so; if it can't
do the task, it says why. The task's **checks** then examine what it left behind: not "does it look
right," but "does it do what was asked."

- **Competency**: every check passed. The yes/no gate.
- **TTC**: wall-clock time to get there, including time spent waiting for help, as in a study of
  people. Agents are orders of magnitude faster than people, and machines vary too, so TTC is
  compared with the participant held fixed. Each result records the waiting time separately.
- **ILF**: how many questions the participant asked the proctor. This should be comparable across
  people and agents, and it moves with how capable the participant is.
- **Effort**: the participant's work, counted rather than timed. **Steps** are its actions (for an
  agent, tool calls); for an agent, **tokens** are everything its model processed and produced.
  Each result also records how much documentation the participant took in. The proctor's work isn't
  counted: ILF already measures the help.

Hold the participant, task and proctor fixed and change only the docset, and any change in competency,
TTC, ILF or effort comes from the docs. Change the participant, its tools or the product instead, and the same
harness measures those.

## The study format

A study is written to the **TTC Study Format** ([SPEC.md](SPEC.md)), a normative standard: what
each file must contain, what a processor must reject, and what a run must do. In brief:

- **`product.md`** is the study, as a Markdown document people read top to bottom. Its structure is
  the 2018 chain: `# Product:` → `## Customer:` → `### Use case:` (with its **Outcome:**) →
  `#### Task:`. Each task carries the exact prompt the participant receives, in a `prompt` code block,
  and links to its checks. Heading levels are fixed, the few fields (`- **Outcome:** ...`) come from
  a closed list, and everything else is prose that `ttc` ignores. That leaves room to make the
  study's argument (why each task exists, what its answer key is) without making the format guess.
- **`<task-id>/checks.yaml`** is the task's *then*, in the sense of a behavior-driven test: given
  its input fixtures and a docset, when the participant does the task, then these checks hold. It's an
  ordered list. Each check can do one thing and name the result: `read` a file, take the final
  `message`, `diff` against the input, bind a `value` (hidden tests, say), compute a `let` expression,
  call an `http` endpoint, `exec` a command, or use a plugin. Any check can carry expectations,
  [expr](https://expr-lang.org/) expressions that must hold, each with the message to report if one
  doesn't. Shared checks live in `checks/` and are spliced in with `include`. Checks need no runtime.
- **Plugins** add actions: any executable, declared in `plugins/<name>/plugin.yaml`, that reads one
  JSON request and writes one JSON result. A check uses one like a built-in (`uses: <name>`).
- **Fixtures** are the fixed assets a task uses. **Input fixtures** (`<task-id>/fixtures/input/`)
  set up the starting state. **Output fixtures** (`<task-id>/fixtures/output/<name>/`) are ending
  states with the outcome the checks must give them: the answer key `competent`, plausible mistakes
  `wrong`, the unchanged input `no-answer`. `product.md` lists them, and `ttc test-checks`
  evaluates every one. Checks that pass everything measure nothing.
- **Docsets** are plain directories, `docsets/<name>/`, named for the date their docs were fetched.
  `ttc` doesn't care how one was made. An empty directory is a valid docset: the participant gets no
  docs, which measures what it already knows.

[`products/tailscale-policy/`](products/tailscale-policy/) is a complete example, and SPEC.md
ends with a minimal one. `ttc show --product <id>` validates a study and prints what it parsed.

## Commands

```sh
go build -o ttc ./cmd/ttc     # or: go install github.com/thoward/ttc-harness/cmd/ttc@latest

ttc show        --product tailscale-policy
ttc test-checks --product tailscale-policy
ttc check       --product tailscale-policy --task node-sharing-receive path/to/end-state/
ttc run         --product tailscale-policy --task node-sharing-receive --docset 2026-12-16
ttc run         --product tailscale-policy --task all --docset 2026-12-16,2026-12-16-ablated,none --reps 3
ttc summarize   results/tailscale-policy --runs node-sharing-receive
```

`run` writes one JSON file per run to `results/<product>/` (or `--out`). Each holds the outcome
(`competent`, `wrong` or `no-answer`) and what each check found; the files the participant changed;
TTC, ILF and effort; every question and
answer; every tool call the participant made; the models used (pinned with `--participant-model` and
`--proctor-model`, defaulting to `claude-haiku-5-5`, and as reported by the backend); and SHA-256
fingerprints of the exact docset, task and prompts, so a rerun can show it used the same inputs.

## The Tailscale study

[`products/tailscale-policy/`](products/tailscale-policy/) is the worked example in the blog post:
five tasks, each a change to a real-looking tailnet policy file, graded by Tailscale's real validate
API. Three use features Tailscale shipped after the participant model's training cutoff; two are
controls. Its docsets are `2026-12-16` (Tailscale's published docs, fetched that day), `2026-12-16-ablated`
(the same docs with the new features' policy-file syntax removed, as if the docs lagged the launch)
and `none`.

To reproduce it (needs Go, `claude`, and `TAILSCALE_API_KEY` for any tailnet; the validate API
never changes a tailnet's policy):

```sh
# 1. Make the docsets. These tools belong to the example, not to ttc.
go run ./products/tailscale-policy/tools/mirror                        # docsets/<today>; ~6 minutes
go run ./products/tailscale-policy/tools/ablate --docset <that date>   # fails loudly if the docs changed under its edits

# 2. Prove the checks work
ttc test-checks --product tailscale-policy

# 3. Run the study: 5 tasks x 3 docsets x 3 repetitions
ttc run --product tailscale-policy --task all --docset <date>,<date>-ablated,none --reps 3

# 4. Summarize
ttc summarize results/tailscale-policy --runs node-sharing-receive
```

Docs change, so a rerun on a later mirror can differ; each result's docset fingerprint shows
whether two runs saw the same docs. Results from the earlier Python version of this harness are in
[`results/archive/python-harness-2026-12/`](results/archive/python-harness-2026-12/). They aren't
comparable with current results: see the limitations below.

## Layout

```
SPEC.md                  the TTC Study Format, version 1
cmd/ttc/                 the command
internal/agent/          the participant/proctor interface, and the claude -p backend
internal/check/          checks files: load, include, evaluate; plugins
internal/hujson/         JSON with comments and trailing commas
internal/product/        product.md: parser and validation
internal/study/          a run, a batch, the summary tables; prompts/ holds the participant's instructions
products/<id>/
  product.md             the study: customers, use cases, outcomes, tasks, prompts, output fixture lists
  <task-id>/checks.yaml  the task's checks
  <task-id>/fixtures/input/   input fixtures: what the participant starts from
  <task-id>/fixtures/output/  output fixtures: ending states with known outcomes (answer key, near misses)
  checks/                shared checks that task checks include
  plugins/<name>/        plugins: plugin.yaml and the program
  docsets/<name>/        the docs a run gives the participant (third-party docs aren't committed)
  tools/                 the product's own tools for making docsets, if any
results/<id>/            one JSON file per run
```

## Limitations

- **Small samples.** Three runs a cell, one participant model, one synthetic regression. Treat results
  as illustrating the method, and rerun before trusting any specific number.
- **The participant's instructions are part of the experiment.** The Python version told the participant
  that `docs/` was its *only* source of truth, and also to ask the expert when stuck. Participants
  resolved that contradiction by refusing correct answers from the expert, which made the harness
  look like it was measuring a docs failure when it was measuring its own prompt. Its archived
  results show it. The participant is now told to rely on the docs instead of memory, to ask when they
  fall short, and to use the expert's answers.
- **The proctor can be wrong**, as a real expert can. The harness records what it said; it doesn't
  correct it.
- **A strong participant hides gaps.** A model that already knows a feature can make missing docs look
  fine. That's why the Tailscale study's new-feature tasks use syntax from after the participant's
  training cutoff, and why the `none` docset exists.
- **A check is only as good as what it can see.** Tailscale's validate API can't see everything a
  task requires (which groups another tailnet may reference, say), so those checks add their own
  expectations, and the output fixtures test those too.
- **Participants have files, not a product.** A participant can read and write files, so a task's
  outcome has to show up in files or in its final message. Tasks whose outcome is a change to a
  running system need an environment for the participant to work in; the plugin protocol reserves
  hooks for setting one up, but `ttc` doesn't have them yet.

## License

MIT. See [LICENSE](LICENSE).
