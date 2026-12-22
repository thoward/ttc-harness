# Product: ttc

- **Format:** ttc-study/1

This study tests ttc's own documentation: do the README, the guides in `docs/`, the spec and the changelog teach someone
to use ttc? It's ttc's docs measured by ttc.

ttc was first released in December 2026, after the participant model's training cutoff, so every task is effectively a
new feature: what the participant knows about ttc can only come from the docs or the expert.

The tasks use **Brewlog**, a small fictional product made for this study: a coffee logger configured with
`brewlog.json`, with a one-page configuration reference. The participant works on a ttc study *of* Brewlog, as someone
setting up their own study would.

Most checks run ttc itself, so ttc must be on `PATH` (or named by `TTC`) when this study runs, and Python 3 for the
check scripts. The strongest checks grade a participant's work by using it: the checks a participant writes are run,
with `ttc check`, against hidden ending states (in `checks/answers/`), and must grade each one correctly.

## Docsets

Each docset is ttc's user documentation (README.md, SPEC.md, CHANGELOG.md and the pages in `docs/`) at a git tag,
made by `tools/docset.sh <tag>`. The pages are flattened into one folder, with their links rewritten, so that the
repo's `docs/commands.md` is `docs/commands.md` in the participant's copy too. Not committed, since git already holds
them.

Results from before 22 December 2026 used docsets named `v0-2-0` and `v0-1-0`: the same pages, not flattened, so the
participant saw `docs/docs/commands.md`.

### Docset: v0.2.0

The docs as released in ttc 0.2.0, on 21 December 2026: the current docs.

### Docset: v0.1.0

The docs as released in ttc 0.1.0, on 20 December 2026. A real gap from ttc's history: runs without a proctor
(`--proctor none`) shipped in 0.2.0, and these docs don't mention them. The `no-proctor-run` task needs that feature;
`read-results` partly does (`proctor_backend: none`). The other tasks need nothing that changed, so they're controls
between this docset and v0.2.0.

### Docset: none

No docs at all. Measures what the participant can do without them.

## Proctor

The proctor stands in for a colleague who knows ttc well. It can search the web, where ttc's repository and current docs
are public.

```prompt
You are answering a question from a colleague who is using ttc (https://github.com/thoward/ttc-harness), a tool that
measures whether documentation gets a reader to a verified outcome. Answer as an experienced ttc user would: use your
own knowledge, and use web search/fetch to check ttc's current documentation or source if you need to. Give a direct,
concise answer. You may show a short snippet if useful, but don't do the colleague's whole task for them.
```

## Customer: A technical writer setting up a study {#writer}

Wants evidence that their docs work, and is setting up their first ttc study. Knows their product and its docs; is new
to ttc.

### Use case: Say what "done" means for a task {#write-checks}

- **Outcome:** The task's checks grade a run correctly: competent when the work is right, wrong when it isn't (saying
  why), and no-answer when the participant changed nothing.

#### Task: write-checks

- **Role:** new feature
- **Fixtures:** [write-checks/fixtures/](write-checks/fixtures/)
- **Checks:** [write-checks/checks.yaml](write-checks/checks.yaml)

The participant's `checks.yaml` is graded by using it: `ttc check` runs it against four hidden ending states (right;
the ratio written as the string `"1:16"`; the grind changed too; nothing changed), which must come out competent,
wrong, wrong and no-answer.

What a participant needs: `docs/writing-checks.md`, especially `diff: start` with `required: true`, `read` with
`parse: json`, and `expect`.

```prompt
We're testing Brewlog's docs with ttc. The study is in `products/brewlog/`, and its one task, `set-ratio`, has its
prompt and fixtures but no checks yet.

Write `products/brewlog/set-ratio/checks.yaml` so that ttc grades a run of `set-ratio` correctly:

- competent only when `brewlog.json`'s default ratio is 1:16 and nothing else in the file changed;
- wrong otherwise, with a message that says what's wrong;
- no-answer when the participant didn't change anything.

Brewlog's configuration reference is in `products/brewlog/docsets/2027-01-05/`.
```

### Use case: Describe a study so ttc can run it {#write-study}

- **Outcome:** ttc reads the study document, finds the customer, use case, task and docsets, and gives the participant
  and the proctor the prompts the brief asked for.

#### Task: write-study

- **Role:** new feature
- **Fixtures:** [write-study/fixtures/](write-study/fixtures/)
- **Checks:** [write-study/checks.yaml](write-study/checks.yaml)

Graded by `ttc show` (the study parses, and has what the brief describes), by comparing the prompt blocks with the
brief's, and by `ttc check` with the participant's study against hidden ending states, which only works if the task
links its checks and fixtures correctly.

What a participant needs: the study format, in `SPEC.md` and `docs/getting-started.md`.

```prompt
We want to test Brewlog's docs with ttc. `brief.md` describes the study we want. The task's fixtures and checks, and
the docsets, are already in `products/brewlog/`.

Write the study document, `products/brewlog/product.md`, so that ttc can run the study the brief describes.
```

## Customer: Someone running studies {#runner}

Runs studies that someone else set up, and needs the right command for each experiment.

### Use case: Measure the docs alone, with no expert to ask {#no-proctor}

- **Outcome:** The command runs the study the way the experiment needs: the right tasks, docsets and repetitions,
  with no proctor, in a named batch.

#### Task: no-proctor-run

- **Role:** new feature
- **Fixtures:** [no-proctor-run/fixtures/](no-proctor-run/fixtures/)
- **Checks:** [no-proctor-run/checks.yaml](no-proctor-run/checks.yaml)

Uses runs without a proctor (`--proctor none`), added in ttc 0.2.0. The check reads the command in `run.sh` without
running it: one `ttc run`, only flags ttc has, and the product, tasks, docsets, repetitions, proctor and batch the
task asks for.

What a participant needs: `docs/commands.md`, the `run` command and "Runs without a proctor".

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. I want to measure its docs on their own: when the participant
can't find something, nobody should answer its questions.

Put the ttc command in `run.sh` (don't run it). It should run every task in the study, with the `2027-01-05` and
`none` docsets, 5 times each, as a batch named `docs-only`.
```

## Customer: Someone reading results {#reader}

Has a set of result files and needs to know what happened in each run.

### Use case: Tell what happened in a set of runs {#read-results}

- **Outcome:** The reader correctly says which runs had help, which gave up, and what TTC includes.

#### Task: read-results

- **Role:** new feature
- **Fixtures:** [read-results/fixtures/](read-results/fixtures/)
- **Checks:** [read-results/checks.yaml](read-results/checks.yaml)

Five real result files from the Tailscale study: three runs with a proctor (ttc 0.1.0 results, which have no
`proctor_backend` field) and two without (0.2.0 results, with `proctor_backend: none`). Two runs had the same ILF, so
only `help_seconds` tells which waited longest.

What a participant needs: `docs/results.md`: `outcome` and `check_message`, `help_seconds`, `proctor_backend`, and
what `ttc_seconds` includes.

```prompt
`results/` has five ttc result files. Answer these questions about them in `answers.json`, giving runs by their
`run_id`:

- `most_time_waiting_for_expert`: which run spent the most time waiting for the expert?
- `gave_up`: which runs ended with the participant giving up?
- `no_expert_available`: which runs had no expert to ask?
- `ttc_includes_time_waiting_for_expert`: does a run's TTC include the time it spent waiting for the expert (true or
  false)?
```
