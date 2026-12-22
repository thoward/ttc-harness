# Product: ttc

- **Format:** ttc-study/1

ttc measures whether documentation gets someone to a verified outcome. A study describes a product's customers,
their use cases, the outcome of each, and tasks whose checks verify the outcome. ttc gives each task to a participant,
an AI agent or a person, with a set of docs and an expert to ask, then checks what the participant left behind. It
records whether they reached the outcome, how long it took (TTC), how many questions they asked (ILF) and how much
work it took. It's a command-line tool (`ttc init`, `mirror`, `show`, `check`, `run`, `summarize`), documented by its
README, the guides in `docs/`, the spec and the changelog.

## Customer: A documentarian {#documentarian}

Documents things for a living: a technical writer, a documentation engineer, a developer advocate, an engineer
who owns their project's docs. Wants evidence that the docs get readers to a working result, and to find where they
don't, before readers do.

### Use case: Try ttc on the starter study {#first-run}

- **Outcome:** The starter study is checked, run with each of its docsets, and its results summarized.

#### Task: first-run

- **Role:** unchanged since 0.1.0
- **Fixtures:** [first-run/fixtures/](first-run/fixtures/)
- **Checks:** [first-run/checks.yaml](first-run/checks.yaml)

```prompt
We've just made ttc's starter study with `ttc init --product widgets`; it's in `products/widgets/`. Write
`first-run.sh`: the commands to check that ttc reads the study, run its task three times with each of its docsets,
and then summarize the results. Don't run it.
```

### Use case: Say what "done" means for a task {#write-checks}

- **Outcome:** The task's checks grade a run correctly: competent when the work is right, wrong when it isn't (saying why), and no-answer when the participant made no attempt.

#### Task: write-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [write-checks/fixtures/](write-checks/fixtures/)
- **Checks:** [write-checks/checks.yaml](write-checks/checks.yaml)

```prompt
We're testing Brewlog's docs with ttc. In our Brewlog study, in `products/brewlog/`, the `set-ratio` task has its prompt and
fixtures but no checks yet.

Write `products/brewlog/set-ratio/checks.yaml` so that ttc grades a run of `set-ratio` correctly:

- competent only when `brewlog.json`'s default ratio is 1:16 and nothing else in the file changed;
- wrong otherwise, with a message that says what's wrong;
- no-answer when the participant didn't change anything.

Brewlog's docs are in `products/brewlog/docsets/2027-01-05/`.
```

#### Task: check-reply

- **Role:** unchanged since 0.1.0
- **Fixtures:** [check-reply/fixtures/](check-reply/fixtures/)
- **Checks:** [check-reply/checks.yaml](check-reply/checks.yaml)

```prompt
In our Brewlog study, in `products/brewlog/`, the `default-grind` task asks the participant a question: it should answer it,
and change nothing. The task has no checks yet.

Write `products/brewlog/default-grind/checks.yaml` so that ttc grades a run of `default-grind` correctly: competent only
when the participant's answer says the default grind is medium-fine, and it changed nothing; wrong otherwise, with a
message that says what's wrong.
```

### Use case: Check work with the product's own tools {#check-with-tools}

- **Outcome:** The task's checks ask the product's own checker, or its API, whether the participant's work is valid, and grade runs correctly.

#### Task: check-with-command

- **Role:** unchanged since 0.1.0
- **Fixtures:** [check-with-command/fixtures/](check-with-command/fixtures/)
- **Checks:** [check-with-command/checks.yaml](check-with-command/checks.yaml)

```prompt
In our Brewlog study, in `products/brewlog/`, the `add-recipe` task has no checks yet. Write `products/brewlog/add-recipe/checks.yaml`
so that ttc grades a run of `add-recipe` correctly:

- competent only when `brewlog.json` has the `cold-brew` recipe the task asks for, and Brewlog's own checker,
  `products/brewlog/tools/brewlog-check`, accepts the configuration;
- wrong otherwise, with a message that says what's wrong;
- no-answer when the participant didn't change anything.

Brewlog's docs are in `products/brewlog/docsets/2027-01-05/`.
```

#### Task: check-with-api

- **Role:** unchanged since 0.1.0
- **Fixtures:** [check-with-api/fixtures/](check-with-api/fixtures/)
- **Checks:** [check-with-api/checks.yaml](check-with-api/checks.yaml)

```prompt
In our Brewlog study, in `products/brewlog/`, the `add-recipe` task has no checks yet. Write `products/brewlog/add-recipe/checks.yaml`
so that ttc grades a run of `add-recipe` correctly:

- competent only when `brewlog.json` has the `cold-brew` recipe the task asks for, and the Brewlog API's validator
  accepts the configuration;
- wrong otherwise, with a message that says what's wrong;
- no-answer when the participant didn't change anything.

When the study runs, our API token will be in the `BREWLOG_TOKEN` environment variable, and the API's address (like
`https://api.brewlog.example`) in `BREWLOG_API_URL`. Brewlog's docs, the API's included, are in
`products/brewlog/docsets/2027-01-05/`.
```

### Use case: Reuse checks across tasks {#reuse-checks}

- **Outcome:** Logic several tasks need is written once, and every task's checks still grade runs correctly.

#### Task: share-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [share-checks/fixtures/](share-checks/fixtures/)
- **Checks:** [share-checks/checks.yaml](share-checks/checks.yaml)

```prompt
In our Brewlog study, in `products/brewlog/`, the `set-temp` task has no checks yet. Write them, in
`products/brewlog/set-temp/checks.yaml`: competent only when the default water temperature is 96 and nothing else in
`brewlog.json` changed; wrong otherwise, saying what's wrong; no-answer when the participant changed nothing.

`set-ratio`'s checks do the same for the ratio. Put what the two tasks' checks have in common in one file that both
include, so it's written once, and change `set-ratio`'s checks to use it.
```

#### Task: write-plugin

- **Role:** unchanged since 0.1.0
- **Fixtures:** [write-plugin/fixtures/](write-plugin/fixtures/)
- **Checks:** [write-plugin/checks.yaml](write-plugin/checks.yaml)

```prompt
Several of our studies need to know which fields of `brewlog.json` a participant changed. In our
Brewlog study, in `products/brewlog/`, write a ttc plugin, `changed-fields`, that reports them, and use it in the checks for `set-temp`,
which has none yet: competent only when the default water temperature is now 96 and nothing else changed; wrong
otherwise, saying what changed; no-answer when the participant changed nothing.
```

### Use case: Fix checks that don't work {#debug-checks}

- **Outcome:** ttc loads the checks, and they grade runs correctly.

#### Task: fix-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [fix-checks/fixtures/](fix-checks/fixtures/)
- **Checks:** [fix-checks/checks.yaml](fix-checks/checks.yaml)

````prompt
`ttc show --product brewlog` fails on our Brewlog study, in `products/brewlog/`:

```
ttc: products/brewlog/product.md:
  task "set-ratio": /home/me/studies/products/brewlog/set-ratio/checks.yaml: changes (checks.yaml): expectation 1: unexpected token EOF (1:14)
 | all(changes, {
 | .............^
```

Fix `products/brewlog/set-ratio/checks.yaml`. While you're at it: a participant who changes nothing is graded `wrong`,
and it should be `no-answer`.
````

### Use case: Try checks by hand {#try-checks}

- **Outcome:** The commands run a task's checks against a directory, from wherever the user is.

#### Task: try-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [try-checks/fixtures/](try-checks/fixtures/)
- **Checks:** [try-checks/checks.yaml](try-checks/checks.yaml)

```prompt
Our Brewlog study is in `/srv/studies` (it's `/srv/studies/products/brewlog`), and I want to try its checks by hand,
from my home directory. In `try.sh`, put the ttc commands to:

1. try `set-ratio`'s checks on the directory `/tmp/samples/ratio-17`;
2. try `default-grind`'s checks on the directory `/tmp/samples/untouched`, with `/tmp/samples/reply.txt` as what the
   participant said.

Don't run them.
```

### Use case: Make a docset from a docs site {#docsets}

- **Outcome:** There's a command that makes the docset, and the study declares it.

#### Task: mirror-docs

- **Role:** unchanged since 0.1.0
- **Fixtures:** [mirror-docs/fixtures/](mirror-docs/fixtures/)
- **Checks:** [mirror-docs/checks.yaml](mirror-docs/checks.yaml)

```prompt
Brewlog's new docs are published at https://docs.brewlog.example/reference/. Put the ttc command that makes a docset
of them, named `2027-02-01`, in `mirror.sh` (don't run it; it's a big site, so stop after 50 pages). Then declare the
docset in our Brewlog study, in `products/brewlog/`, so we can run with it once it's made.
```

### Use case: Study a person {#people}

- **Outcome:** The command runs a session with a person, under a pseudonym, with a person answering their questions, in the study's batch.

#### Task: human-session

- **Role:** unchanged since 0.1.0
- **Fixtures:** [human-session/fixtures/](human-session/fixtures/)
- **Checks:** [human-session/checks.yaml](human-session/checks.yaml)

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. Dana Whitfield, one of our baristas, has agreed to try its
`set-ratio` task with the `2027-01-05` docs, at my terminal, and I'll answer their questions myself. In the study we
call them p07, and their session is part of our `pilot`.

Put the ttc command in `run.sh`. Don't run it.
```

### Use case: Tell what happened in a set of runs {#read-results}

- **Outcome:** The documentarian correctly says which runs had help, which gave up, and what TTC includes.

#### Task: read-results

- **Role:** changed in 0.2.0
- **Fixtures:** [read-results/fixtures/](read-results/fixtures/)
- **Checks:** [read-results/checks.yaml](read-results/checks.yaml)

```prompt
`results/` has five ttc result files. Answer these questions about them in `answers.json`, giving runs by their
`run_id`:

- `most_time_waiting_for_expert`: which run spent the most time waiting for the expert?
- `gave_up`: which runs ended with the participant giving up?
- `no_expert_available`: which runs had no expert to ask?
- `ttc_includes_time_waiting_for_expert`: does a run's TTC include the time it spent waiting for the expert (true or
  false)?
```

## Customer: A product manager {#product-manager}

Owns the product's description: who its customers are, what they need to do and what done looks like, and may
write the study document itself. Uses ttc to know whether the docs for a release do their job, to coordinate the docs
with releases, and, since a task that fails with good docs may be a product bug, as an integration test of the
product.

### Use case: Decide whether ttc can answer a question about their docs {#fit}

- **Outcome:** The product manager correctly says which of their team's questions a ttc study can answer.

#### Task: fit

- **Role:** unchanged since 0.1.0
- **Fixtures:** [fit/fixtures/](fit/fixtures/)
- **Checks:** [fit/checks.yaml](fit/checks.yaml)

```prompt
Our docs team listed what we want to know about our docs, in `questions.md`. Which of these questions could a ttc
study answer? In `answers.json`, put `true` or `false` for each.
```

### Use case: Describe the product so ttc can test it {#write-study}

- **Outcome:** ttc reads the study document, finds the customer, use case, tasks and docsets, and gives the participant and the proctor the prompts the brief asks for.

#### Task: write-study

- **Role:** unchanged since 0.1.0
- **Fixtures:** [write-study/fixtures/](write-study/fixtures/)
- **Checks:** [write-study/checks.yaml](write-study/checks.yaml)

```prompt
We want to test Brewlog's docs with ttc. `brief.md` describes the study we want. The tasks' fixtures and checks, and
the docsets, are already in `products/brewlog/`.

Write the study document, `products/brewlog/product.md`, so that ttc can run the study the brief describes.
```

### Use case: Design a fair comparison {#design}

- **Outcome:** The study compares the docsets it should, with results grouped so the tasks that test a change are kept apart from the controls, and each task asks the right expert.

#### Task: roles-and-controls

- **Role:** unchanged since 0.1.0
- **Fixtures:** [roles-and-controls/fixtures/](roles-and-controls/fixtures/)
- **Checks:** [roles-and-controls/checks.yaml](roles-and-controls/checks.yaml)

```prompt
We rewrote the part of Brewlog's configuration page that explains how to change a setting. The new docs are in
`products/brewlog/docsets/2027-02-01/`, beside the old ones. In our Brewlog study, in `products/brewlog/`, `set-ratio` and `set-temp`
depend on that advice; `default-grind` and `add-recipe` don't.

Set the study up so we can compare the old docs, the new docs and no docs at all, with results that keep the tasks
that test the rewrite apart from the ones it shouldn't change.
```

#### Task: task-proctor

- **Role:** unchanged since 0.1.0
- **Fixtures:** [task-proctor/fixtures/](task-proctor/fixtures/)
- **Checks:** [task-proctor/checks.yaml](task-proctor/checks.yaml)

```prompt
In our Brewlog study, in `products/brewlog/`, when a participant doing `add-recipe` asks for help, the question should go to an expert
on Brewlog Cloud's API, with exactly this prompt:

> You are an engineer on Brewlog Cloud's API team, answering a colleague's question about the API. Answer directly and briefly.

The other tasks keep the study's current expert. Change the study.
```

### Use case: Draw conclusions from a summary {#interpret}

- **Outcome:** The product manager correctly says what the summary shows about the docs, and what it can't show.

#### Task: interpret-summary

- **Role:** unchanged since 0.1.0
- **Fixtures:** [interpret-summary/fixtures/](interpret-summary/fixtures/)
- **Checks:** [interpret-summary/checks.yaml](interpret-summary/checks.yaml)

```prompt
`summary.md` is the summary of our Brewlog study. Answer these questions in `answers.json`:

- `uninformative_task`: which task can't tell us anything about the docs?
- `set_ratio_questions_with_2027_01_05`: how many questions did participants ask, in all, doing `set-ratio` with the
  `2027-01-05` docs?
- `better_docset_for_rewrite_tasks`: which docset did better on the tasks that test the rewrite?
- `what_add_recipe_shows`: what does `add-recipe`'s result show? One of: `"the rewrite made add-recipe harder"`,
  `"something other than the docs changed"` or `"add-recipe needs more runs"`.
```

## Customer: A DevOps or platform engineer {#platform-engineer}

Runs the pipelines. Installs ttc on build servers, runs studies in CI as docs and product change, and keeps the
results comparable from one run to the next.

### Use case: Install ttc on a build server {#get-started}

- **Outcome:** ttc is installed, and there's a starter study to edit.

#### Task: get-started

- **Role:** unchanged since 0.1.0
- **Fixtures:** [get-started/fixtures/](get-started/fixtures/)
- **Checks:** [get-started/checks.yaml](get-started/checks.yaml)

```prompt
We're going to measure our product's docs with ttc. Write `setup.sh`: the commands to install the latest ttc on our
build server, which runs Linux on 64-bit ARM, check that it installed, and create a starter study for our product,
Brewlog, with the study id `brewlog`. Don't run it.
```

### Use case: Measure the docs alone, with no expert to ask {#no-proctor}

- **Outcome:** The command runs the study the way the experiment needs: the right tasks, docsets and repetitions, with no proctor, in a named batch.

#### Task: no-proctor-run

- **Role:** changed in 0.2.0
- **Fixtures:** [no-proctor-run/fixtures/](no-proctor-run/fixtures/)
- **Checks:** [no-proctor-run/checks.yaml](no-proctor-run/checks.yaml)

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. I want to measure its docs on their own: when the participant
can't find something, nobody should answer its questions.

Put the ttc command in `run.sh` (don't run it). It should run every task in the study, with the `2027-01-05` and
`none` docsets, 5 times each, as a batch named `docs-only`.
```

### Use case: Run with other models {#models}

- **Outcome:** The command runs the participant and the expert on the models and services asked for.

#### Task: other-models

- **Role:** unchanged since 0.1.0
- **Fixtures:** [other-models/fixtures/](other-models/fixtures/)
- **Checks:** [other-models/checks.yaml](other-models/checks.yaml)

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. Put the ttc command in `run.sh` (don't run it) to run its
`set-ratio` task with the `2027-01-05` docset 3 times, with Gemini 2.5 Flash (`gemini-2.5-flash`), through Gemini's
API, as the participant, and Claude Haiku 5.5 (`claude-haiku-5-5`), through the Claude API, answering its
questions.
```

### Use case: Add runs to an experiment {#batches}

- **Outcome:** The new runs join the earlier ones, made the same way, so they can be compared.

#### Task: add-to-batch

- **Role:** unchanged since 0.1.0
- **Fixtures:** [add-to-batch/fixtures/](add-to-batch/fixtures/)
- **Checks:** [add-to-batch/checks.yaml](add-to-batch/checks.yaml)

````prompt
We have a ttc study of Brewlog in `products/brewlog/`. Yesterday we ran:

```sh
ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 3 --parallel 2 --batch jan-baseline
```

Put the ttc command in `run.sh` (don't run it) for 2 more runs of the task, so 5 in all, in the same batch, so that we
can compare all of them fairly.
````

### Use case: Summarize and compare batches {#summarize}

- **Outcome:** The command shows the batches side by side, with the detail asked for.

#### Task: summarize

- **Role:** unchanged since 0.1.0
- **Fixtures:** [summarize/fixtures/](summarize/fixtures/)
- **Checks:** [summarize/checks.yaml](summarize/checks.yaml)

```prompt
`results/brewlog/` has two batches of our Brewlog study, `jan-baseline` and `feb-docs`. Put the ttc command in
`summarize.sh` (don't run it) that shows the two side by side, with a row for each run of `set-ratio`.
```

### Use case: Know which runs can be compared {#comparable}

- **Outcome:** The engineer correctly says which runs were the same experiment, why the others weren't, and what happened to runs that errored.

#### Task: same-experiment

- **Role:** unchanged since 0.1.0
- **Fixtures:** [same-experiment/fixtures/](same-experiment/fixtures/)
- **Checks:** [same-experiment/checks.yaml](same-experiment/checks.yaml)

```prompt
`results/brewlog/` has five results of our Brewlog study's `set-ratio` task, from three batches. Answer these
questions in `answers.json`, naming runs by their `run_id`:

- `same_experiment_as_first`: which of the other runs were exactly the same experiment as `brewlog__set-ratio__2027-01-05__52e6b438`?
- `docs_changed`: which run had different docs from `brewlog__set-ratio__2027-01-05__52e6b438`, although its docset has the same name?
- `instructions_changed`: which run gave the participant different instructions?
- `errored_in_jan_baseline`: how many runs of the `jan-baseline` batch errored?
- `errored_runs_retried`: did ttc retry them (true or false)?
```

## Docsets

### Docset: v0.2.0

ttc's documentation as released in ttc 0.2.0, on 21 December 2026: README.md, SPEC.md, CHANGELOG.md and the pages in
`docs/`, made by `tools/docset.sh v0.2.0`.

### Docset: v0.1.0

ttc's documentation as released in ttc 0.1.0, on 20 December 2026, made by `tools/docset.sh v0.1.0`.

### Docset: none

No docs.

## Proctor

A colleague who knows ttc well, and can search the web.

```prompt
You are answering a question from a colleague who is using ttc (https://github.com/thoward/ttc-harness), a tool that
measures whether documentation gets a reader to a verified outcome. Answer as an experienced ttc user would: use your
own knowledge, and use web search/fetch to check ttc's current documentation or source if you need to. Give a direct,
concise answer. You may show a short snippet if useful, but don't do the colleague's whole task for them.
```
