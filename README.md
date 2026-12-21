# ttc-harness

`ttc` measures whether documentation works: whether a reader who has never seen a product, given
only its docs, reaches a verified outcome, how much effort that takes, and how often they need help.
The metrics are **Time to Competency (TTC)** and **Independent Learning Factor (ILF)**, from
[Functional Documentation Testing](https://thoward37.me/blog/articles/functional-documentation-testing/)
(2018). This tool applies them to agent readers, as described in
[Docs That Work for Agents (And How to Prove It)](https://thoward37.me/blog/articles/docs-that-work-for-agents-(and-how-to-prove-it)/)
(2026).

`ttc` is a single Go binary. The only other thing it needs is an agent to run the reader and the
proctor; today that's the [Claude Code CLI](https://claude.com/claude-code) (`claude`, logged in, on
your `PATH`). Agents sit behind a small interface (`internal/agent`), so another backend, such as
calling a model API directly, can be added without touching the rest.

## The idea

A **product** has **customers**. Each customer has **use cases**, each use case produces an
**outcome**, and each outcome has **tasks** whose **checks** prove whether it happened.

For one task, a **reader** (an agent) works in a sandbox: a fresh temporary directory outside this
repo holding the task, the files it starts from, and one **docset**, with tools to read, search and
write files there and nothing else: no shell, no web, no source code. When the docs don't answer
something, it asks a **proctor**, which plays the expert a real user would ask: it has its own
knowledge and the open web, but never sees the answer key. A **check** then grades the answer: not
"does it look right," but "does it do what was asked."

- **Competency**: the check passed. The yes/no gate.
- **TTC**: the reader's effort to get there, in **tokens** its model processed and produced, from
  its own transcript. For a person, time is the natural measure. For an agent, wall-clock time varies
  with the machine, the network and load, so it isn't a fair measure; tokens don't. Each result
  also records tool calls, turns and how much documentation the reader pulled into context, and
  wall-clock time for reference only.
- **ILF**: how many questions the reader asked the proctor.

Hold the reader, task and proctor fixed and change only the docset, and any change in competency,
TTC or ILF comes from the docs. Change the reader, its tools or the product instead, and the same
harness measures those.

## The study document: `product.md`

Each product has one `product.md`, the single source of truth for its study. It's a literate
Markdown document: prose for people, with headings, labelled bullets and labelled code blocks that
`ttc` reads. The hierarchy is the 2018 chain:

````markdown
# Product: <name>
## Docsets                     - **<name>**: <description>
## Proctor                     ```prompt   (the proctor's system prompt)
## Check base: <name>          a shared check that tasks can extend
## Customer: <name> {#id}
### Use case: <name> {#id}     - **Outcome:** <what this use case produces>
#### Task: <id>                - **Role:**  - **Workspace:**  - **Answer:**
                               ```prompt   (exactly what the reader gets as task.md)
##### Check                    - **Extends:**  - **Parse:**  - **Pass message:**
                               ```let <name>  ```rule fail="<message>"  ```append <key>
                               ```http  ```exec
##### Fixtures                 - pass|fail `<path>`: <why>
````

Everything else (other headings, paragraphs, unlabelled code blocks) is prose that `ttc` ignores.
The full format is documented in [`internal/product/parse.go`](internal/product/parse.go), and
[`products/tailscale-policy/product.md`](products/tailscale-policy/product.md) is a complete
example. `ttc show --product <id>` prints what it parsed.

**Checks** need no runtime. A check parses the answer (`json`, `hujson` or `text`), evaluates
`let` and `rule` expressions against it (in [expr](https://expr-lang.org/)), appends hidden data
(tests the reader never sees, for example), and can send the result to a live validator over HTTP,
judging the response with another expression. For anything that can't express, an `exec` check runs
a command of your own: exit code 0 passes, 1 fails.

**Fixtures** are the files that prove a check works: the starting point and plausible wrong answers
must fail, and the answer key must pass. `ttc test-checks` grades every fixture and fails if any
check misjudges one. A check that passes everything measures nothing.

**Docsets** are directories under `products/<id>/docsets/<name>/`. `ttc` doesn't care how one was
made: mirrored from a live site, edited, written by hand. An empty directory is a valid docset: the
reader gets no docs, which measures what it already knows.

## Commands

```sh
go build -o ttc ./cmd/ttc     # or: go install github.com/thoward/ttc-harness/cmd/ttc@latest

ttc show        --product tailscale-policy
ttc test-checks --product tailscale-policy
ttc check       --product tailscale-policy --task node-sharing-receive answer.json
ttc run         --product tailscale-policy --task node-sharing-receive --docset 2026-12-16
ttc run         --product tailscale-policy --task all --docset 2026-12-16,2026-12-16-ablated,none --reps 3
ttc summarize   results/tailscale-policy --runs node-sharing-receive
```

`run` writes one JSON file per run to `results/<product>/` (or `--out`). Each holds the outcome
(`competent`, `wrong` or `no-answer`), TTC, ILF and the other effort measures; every question and
answer; every tool call the reader made; the models used (pinned with `--reader-model` and
`--proctor-model`, defaulting to `claude-haiku-5-5`, and as reported by the backend); and SHA-256
fingerprints of the exact docset, task and prompts, so a rerun can show it used the same inputs.

## The Tailscale study

[`products/tailscale-policy/`](products/tailscale-policy/) is the worked example in the blog post:
five tasks, each a change to a real-looking tailnet policy file, graded by Tailscale's real validate
API. Three use features Tailscale shipped after the reader model's training cutoff; two are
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
cmd/ttc/                 the command
internal/agent/          the reader/proctor interface, and the claude -p backend
internal/check/          checks: parse, let, rules, append, http, exec
internal/hujson/         JSON with comments and trailing commas
internal/product/        product.md: the format and its parser
internal/study/          a run, a batch, the summary tables; prompts/ holds the reader's prompt
products/<id>/
  product.md             the study: customers, use cases, outcomes, tasks, checks, fixtures
  fixtures/<task>/       workspace/ (what the reader starts from), solution, near misses
  docsets/<name>/        the docs a run gives the reader (third-party docs aren't committed)
  tools/                 the product's own tools for making docsets, if any
results/<id>/            one JSON file per run
```

## Limitations

- **Small samples.** Three runs a cell, one reader model, one synthetic regression. Treat results
  as illustrating the method, and rerun before trusting any specific number.
- **The reader's instructions are part of the experiment.** The Python version told the reader
  that `docs/` was its *only* source of truth, and also to ask the expert when stuck. Readers
  resolved that contradiction by refusing correct answers from the expert, which made the harness
  look like it was measuring a docs failure when it was measuring its own prompt. Its archived
  results show it. The reader is now told to rely on the docs instead of memory, to ask when they
  fall short, and to use the expert's answers.
- **The proctor can be wrong**, as a real expert can. The harness records what it said; it doesn't
  correct it.
- **A strong reader hides gaps.** A model that already knows a feature can make missing docs look
  fine. That's why the Tailscale study's new-feature tasks use syntax from after the reader's
  training cutoff, and why the `none` docset exists.
- **A check is only as good as what it can see.** Tailscale's validate API can't see everything a
  task requires (which groups another tailnet may reference, say), so those checks add their own
  rules, and the fixtures test those rules too.

## License

MIT. See [LICENSE](LICENSE).
