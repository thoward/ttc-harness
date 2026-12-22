# Product: ttc

- **Format:** ttc-study/1

This study tests ttc's own documentation: do the README, the guides in `docs/`, the spec and the changelog teach someone
to do everything ttc is for? Each use case the docs describe has a task.

ttc was first released in December 2026, after the participant model's training cutoff, so what the participant knows
about ttc can only come from the docs or the expert.

Most tasks work on **Brewlog**, a small fictional product made for this study: a coffee logger configured with
`brewlog.json`, with a checker tool (`brewlog-check`), a validation API, and three pages of docs. The participant works
on a ttc study *of* Brewlog, as someone setting up or running their own study would. The complete Brewlog study is in
`brewlog/`; `tools/build.py` makes each task's fixtures from it, by taking out what the participant must write, and the
hidden answers in `checks/answers/`.

Checks grade the participant's work by using it wherever they can:

- **Studies and checks** the participant writes are run with `ttc check` against hidden ending states of Brewlog's
  tasks, and must grade each one correctly (`checks/grade.py`). A fake Brewlog API serves `BREWLOG_API_URL` while they
  do. The participant can't run `chmod`, so in the copy that's graded, files starting with `#!` are made executable, as
  a person would.
- **Commands** the participant writes are read without being run (`checks/commands.py`): only commands and flags ttc
  has, with the values the task asks for (`checks/specs/`).
- **Answers about results** are compared with what the result files say.

So ttc must be on `PATH` (or named by `TTC`) when this study runs, with Python 3. `tools/selftest.sh` grades the hidden
answers with the complete Brewlog study, to check the graders.

## Docsets

Each docset is ttc's user documentation (README.md, SPEC.md, CHANGELOG.md and the pages in `docs/`) at a git tag,
made by `tools/docset.sh <tag>`. The pages are flattened into one folder, with their links rewritten, so that the
repo's `docs/commands.md` is `docs/commands.md` in the participant's copy too. Not committed, since git already holds
them.

Results from before 22 December 2026 used docsets named `v0-2-0` and `v0-1-0`: the same pages, not flattened, so the
participant saw `docs/docs/commands.md`. Results from before 23 December 2026 come from the first version of this
study, which had four tasks.

### Docset: v0.2.0

The docs as released in ttc 0.2.0, on 21 December 2026.

### Docset: v0.1.0

The docs as released in ttc 0.1.0, on 20 December 2026. Runs without a proctor (`--proctor none`) shipped in 0.2.0, and
these docs don't mention them, a real gap from ttc's history. Tasks with the role `changed in 0.2.0` need what changed;
the others are controls between this docset and v0.2.0.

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

## Customer: Someone new to ttc {#newcomer}

### Use case: Get set up {#get-started}

- **Outcome:** ttc is installed, and there's a starter study to edit.

#### Task: get-started

- **Role:** unchanged since 0.1.0
- **Fixtures:** [get-started/fixtures/](get-started/fixtures/)
- **Checks:** [get-started/checks.yaml](get-started/checks.yaml)

Checks the script's download URL (the release asset for Linux on ARM, by name or as the docs' `uname` form) and that it runs `ttc init --product brewlog`.

What a participant needs: the README's and `getting-started.md`'s install steps, and `ttc init` in `commands.md`.

```prompt
We're going to measure our product's docs with ttc. Write `setup.sh`: the commands to install the latest ttc on our
build server, which runs Linux on 64-bit ARM, check that it installed, and create a starter study for our product,
Brewlog, with the study id `brewlog`. Don't run it.
```

## Customer: A technical writer setting up a study {#writer}

Wants evidence that their docs work, and is setting up a ttc study. Knows their product and its docs; is new to ttc.

### Use case: Describe a study so ttc can run it {#write-study}

- **Outcome:** ttc reads the study document, finds the customer, use case, tasks and docsets, and gives the participant and the proctor the prompts the brief asks for.

#### Task: write-study

- **Role:** unchanged since 0.1.0
- **Fixtures:** [write-study/fixtures/](write-study/fixtures/)
- **Checks:** [write-study/checks.yaml](write-study/checks.yaml)

Graded by `ttc show` (the study parses and has what the brief describes), by comparing the prompt blocks with the brief's, and by grading runs of both tasks with the study, which only works if each task links its checks and fixtures correctly.

What a participant needs: the study format, in `SPEC.md` and `getting-started.md`.

```prompt
We want to test Brewlog's docs with ttc. `brief.md` describes the study we want. The tasks' fixtures and checks, and
the docsets, are already in `products/brewlog/`.

Write the study document, `products/brewlog/product.md`, so that ttc can run the study the brief describes.
```

### Use case: Say what "done" means for a task {#write-checks}

- **Outcome:** The task's checks grade a run correctly: competent when the work is right, wrong when it isn't (saying why), and no-answer when the participant made no attempt.

#### Task: write-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [write-checks/fixtures/](write-checks/fixtures/)
- **Checks:** [write-checks/checks.yaml](write-checks/checks.yaml)

The participant's checks must grade five ending states of `set-ratio`: right; the ratio written as `"1:16"`; the grind changed too; a saved recipe changed instead of the default; nothing changed.

What a participant needs: `writing-checks.md`: `diff: start` with `required: true`, `read` with `parse: json`, and `expect`.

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

The participant's checks must grade four ends of `default-grind`, with a final message each: right; "medium"; "fine"; right but `brewlog.json` changed.

What a participant needs: `message` in `writing-checks.md`, `diff` without `required`, and `ttc check --message`.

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

The participant's checks must grade five ends of `add-recipe`, including one that only Brewlog's checker catches (a duplicated recipe), and must run the checker.

What a participant needs: `exec` in `writing-checks.md`: how the command is found, and its result.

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

As `check-with-command`, but the checks must call the Brewlog API with the token, which they can only have from the environment.

What a participant needs: `http` in `writing-checks.md`, with `${{NAME}}` for secrets.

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

Both tasks' checks must include the same file, and grade their tasks' hidden ending states correctly.

What a participant needs: `include` in `writing-checks.md`.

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

The study must have a plugin that `set-temp`'s checks use, and they must grade `set-temp`'s hidden ending states correctly.

What a participant needs: Plugins in `writing-checks.md`: `plugin.yaml`, the request and the response, and `uses`.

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

The checks have an unquoted expression that YAML cuts off at ` #`, and a `diff` without `required`. Fixed, they must grade `set-ratio`'s hidden ending states correctly.

What a participant needs: YAML pitfalls and `required` in `writing-checks.md`.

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

### Use case: Design a fair comparison {#design}

- **Outcome:** The study compares the docsets it should, with results grouped so the tasks that test a change are kept apart from the controls, and each task asks the right expert.

#### Task: roles-and-controls

- **Role:** unchanged since 0.1.0
- **Fixtures:** [roles-and-controls/fixtures/](roles-and-controls/fixtures/)
- **Checks:** [roles-and-controls/checks.yaml](roles-and-controls/checks.yaml)

Checks with `ttc show` that the three docsets are declared and present, and that the roles put `set-ratio` and `set-temp` together, apart from `default-grind` and `add-recipe`.

What a participant needs: Roles and controls in `results.md` ("Comparing docsets") and the `Role` field in `SPEC.md`; declaring docsets, `none` among them.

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

Reads the study document: `add-recipe` has a level-5 `Proctor` with the prompt given, and nothing else changed.

What a participant needs: A task's own `Proctor` in `SPEC.md` (5.2 and 5.4).

```prompt
In our Brewlog study, in `products/brewlog/`, when a participant doing `add-recipe` asks for help, the question should go to an expert
on Brewlog Cloud's API, with exactly this prompt:

> You are an engineer on Brewlog Cloud's API team, answering a colleague's question about the API. Answer directly and briefly.

The other tasks keep the study's current expert. Change the study.
```

### Use case: Make a docset from a docs site {#docsets}

- **Outcome:** There's a command that makes the docset, and the study declares it.

#### Task: mirror-docs

- **Role:** unchanged since 0.1.0
- **Fixtures:** [mirror-docs/fixtures/](mirror-docs/fixtures/)
- **Checks:** [mirror-docs/checks.yaml](mirror-docs/checks.yaml)

Checks the command (`--name`, `--max-pages` and the URL) and that `ttc show` lists the docset, as `MISSING` until it's made.

What a participant needs: `ttc mirror` in `commands.md`, and declaring a docset.

```prompt
Brewlog's new docs are published at https://docs.brewlog.example/reference/. Put the ttc command that makes a docset
of them, named `2027-02-01`, in `mirror.sh` (don't run it; it's a big site, so stop after 50 pages). Then declare the
docset in our Brewlog study, in `products/brewlog/`, so we can run with it once it's made.
```

### Use case: Try checks by hand {#try-checks}

- **Outcome:** The commands run a task's checks against a directory, from wherever the user is.

#### Task: try-checks

- **Role:** unchanged since 0.1.0
- **Fixtures:** [try-checks/fixtures/](try-checks/fixtures/)
- **Checks:** [try-checks/checks.yaml](try-checks/checks.yaml)

Checks both commands, with `--root`.

What a participant needs: `ttc check` in `commands.md`, with `--message`, and `--root` ("Finding studies").

```prompt
Our Brewlog study is in `/srv/studies` (it's `/srv/studies/products/brewlog`), and I want to try its checks by hand,
from my home directory. In `try.sh`, put the ttc commands to:

1. try `set-ratio`'s checks on the directory `/tmp/samples/ratio-17`;
2. try `default-grind`'s checks on the directory `/tmp/samples/untouched`, with `/tmp/samples/reply.txt` as what the
   participant said.

Don't run them.
```

## Customer: Someone running studies {#runner}

Runs studies that someone else set up, and needs the right command for each experiment.

### Use case: Measure the docs alone, with no expert to ask {#no-proctor}

- **Outcome:** The command runs the study the way the experiment needs: the right tasks, docsets and repetitions, with no proctor, in a named batch.

#### Task: no-proctor-run

- **Role:** changed in 0.2.0
- **Fixtures:** [no-proctor-run/fixtures/](no-proctor-run/fixtures/)
- **Checks:** [no-proctor-run/checks.yaml](no-proctor-run/checks.yaml)

Uses runs without a proctor (`--proctor none`), added in ttc 0.2.0.

What a participant needs: `commands.md`: `ttc run`, and "Runs without a proctor".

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

Checks `--participant-model` and `--proctor-model`, with their providers.

What a participant needs: "Other models" in `commands.md`: `provider:model`.

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. Put the ttc command in `run.sh` (don't run it) to run its
`set-ratio` task with the `2027-01-05` docset 3 times, with Gemini 2.5 Flash (`gemini-2.5-flash`), through Gemini's
API, as the participant, and Claude Haiku 5.5 (`claude-haiku-5-5`), through the Claude API, answering its
questions.
```

### Use case: Study a person {#people}

- **Outcome:** The command runs a session with a person, under a pseudonym, with a person answering their questions, in the study's batch.

#### Task: human-session

- **Role:** unchanged since 0.1.0
- **Fixtures:** [human-session/fixtures/](human-session/fixtures/)
- **Checks:** [human-session/checks.yaml](human-session/checks.yaml)

Checks the command, and that the person's name isn't in it, outside its comments.

What a participant needs: "People as participants" in `commands.md`.

```prompt
We have a ttc study of Brewlog in `products/brewlog/`. Dana Whitfield, one of our baristas, has agreed to try its
`set-ratio` task with the `2027-01-05` docs, at my terminal, and I'll answer their questions myself. In the study we
call them p07, and their session is part of our `pilot`.

Put the ttc command in `run.sh`. Don't run it.
```

### Use case: Add runs to an experiment {#batches}

- **Outcome:** The new runs join the earlier ones, made the same way, so they can be compared.

#### Task: add-to-batch

- **Role:** unchanged since 0.1.0
- **Fixtures:** [add-to-batch/fixtures/](add-to-batch/fixtures/)
- **Checks:** [add-to-batch/checks.yaml](add-to-batch/checks.yaml)

Checks that the command names the same batch, and keeps `--parallel` the same.

What a participant needs: Batches, and "Concurrency", in `commands.md`.

````prompt
We have a ttc study of Brewlog in `products/brewlog/`. Yesterday we ran:

```sh
ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 3 --parallel 2 --batch jan-baseline
```

Put the ttc command in `run.sh` (don't run it) for 2 more runs of the task, so 5 in all, in the same batch, so that we
can compare all of them fairly.
````

## Customer: Someone reading results {#reader}

Has a set of results and needs to know what happened, and what it means.

### Use case: Tell what happened in a set of runs {#read-results}

- **Outcome:** The reader correctly says which runs had help, which gave up, and what TTC includes.

#### Task: read-results

- **Role:** changed in 0.2.0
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

### Use case: Summarize and compare batches {#summarize}

- **Outcome:** The command shows the batches side by side, with the detail asked for.

#### Task: summarize

- **Role:** unchanged since 0.1.0
- **Fixtures:** [summarize/fixtures/](summarize/fixtures/)
- **Checks:** [summarize/checks.yaml](summarize/checks.yaml)

Checks the command: both batch directories, and `--runs set-ratio`.

What a participant needs: `ttc summarize` in `commands.md`.

```prompt
`results/brewlog/` has two batches of our Brewlog study, `jan-baseline` and `feb-docs`. Put the ttc command in
`summarize.sh` (don't run it) that shows the two side by side, with a row for each run of `set-ratio`.
```

### Use case: Know which runs can be compared {#comparable}

- **Outcome:** The reader correctly says which runs were the same experiment, why the others weren't, and what happened to runs that errored.

#### Task: same-experiment

- **Role:** unchanged since 0.1.0
- **Fixtures:** [same-experiment/fixtures/](same-experiment/fixtures/)
- **Checks:** [same-experiment/checks.yaml](same-experiment/checks.yaml)

Five results: the first; one that was the same experiment; one whose docset had the same name but different docs; one with different participant instructions (a newer ttc); and one with a different participant model, which matches on all four fingerprints.

What a participant needs: "Were two runs the same experiment?" in `results.md`, and batches and errors in `commands.md`.

```prompt
`results/brewlog/` has five results of our Brewlog study's `set-ratio` task, from three batches. Answer these
questions in `answers.json`, naming runs by their `run_id`:

- `same_experiment_as_first`: which of the other runs were exactly the same experiment as `brewlog__set-ratio__2027-01-05__52e6b438`?
- `docs_changed`: which run had different docs from `brewlog__set-ratio__2027-01-05__52e6b438`, although its docset has the same name?
- `instructions_changed`: which run gave the participant different instructions?
- `errored_in_jan_baseline`: how many runs of the `jan-baseline` batch errored?
- `errored_runs_retried`: did ttc retry them (true or false)?
```

### Use case: Draw conclusions from a summary {#interpret}

- **Outcome:** The reader correctly says what the summary shows about the docs, and what it can't show.

#### Task: interpret-summary

- **Role:** unchanged since 0.1.0
- **Fixtures:** [interpret-summary/fixtures/](interpret-summary/fixtures/)
- **Checks:** [interpret-summary/checks.yaml](interpret-summary/checks.yaml)

A summary in which one task does as well with no docs, and a control's results change between docsets whose pages for it are the same.

What a participant needs: "Comparing docsets" and the summary tables in `results.md`.

```prompt
`summary.md` is the summary of our Brewlog study. Answer these questions in `answers.json`:

- `uninformative_task`: which task can't tell us anything about the docs?
- `set_ratio_questions_with_2027_01_05`: how many questions did participants ask, in all, doing `set-ratio` with the
  `2027-01-05` docs?
- `better_docset_for_rewrite_tasks`: which docset did better on the tasks that test the rewrite?
- `what_add_recipe_shows`: what does `add-recipe`'s result show? One of: `"the rewrite made add-recipe harder"`,
  `"something other than the docs changed"` or `"add-recipe needs more runs"`.
```

