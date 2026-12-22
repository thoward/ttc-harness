# The ttc study

[`product.md`](product.md) describes ttc, its customers, their use cases and the tasks; ttc reads it. This file is
about the study itself: why it's built this way, and how.

The study tests ttc's own documentation: do the README, the guides in `docs/`, the spec and the changelog teach
someone to do everything ttc is for? Each use case the docs describe has a task.

ttc was first released in December 2026, after the participant model's training cutoff, so what the participant knows
about ttc can only come from the docs or the expert.

## Brewlog

Most tasks work on **Brewlog**, a small fictional product made for this study: a coffee logger configured with
`brewlog.json`, with a checker tool (`brewlog-check`), a validation API, and three pages of docs. The participant works
on a ttc study *of* Brewlog, as someone setting up or running their own study would. The complete Brewlog study is in
`brewlog/`; `tools/build.py` makes each task's fixtures from it, by taking out what the participant must write, and the
hidden answers in `checks/answers/`.

## Checks

Checks grade the participant's work by using it wherever they can:

- **Studies and checks** the participant writes are run with `ttc check` against hidden ending states of Brewlog's
  tasks, and must grade each one correctly (`checks/grade.py`). A fake Brewlog API serves `BREWLOG_API_URL` while they
  do. The participant can't run `chmod`, so in the copy that's graded, files starting with `#!` are made executable, as
  a person would.
- **Commands** the participant writes are read without being run (`checks/commands.py`): only commands and flags ttc
  has, with the values the task asks for (`checks/specs/`).
- **Answers** to questions are compared with the right ones: for results, what the result files say.

So ttc must be on `PATH` (or named by `TTC`) when this study runs, with Python 3. `tools/selftest.sh` grades the hidden
answers with the complete Brewlog study, and `tools/solutions.py` grades a right answer, near misses and the untouched
fixtures for every task, to check the graders.

## Roles

- **changed in 0.2.0**: the task needs something that changed between 0.1.0 and 0.2.0. Runs without a proctor
  (`--proctor none`) shipped in 0.2.0, and the 0.1.0 docs don't mention them, a real gap from ttc's history.
- **unchanged since 0.1.0**: a control between the `v0.1.0` and `v0.2.0` docsets. If one moves between them,
  something other than the docs changed.

## Docsets

Each docset is ttc's user documentation at a git tag, made by `tools/docset.sh <tag>`. The pages are flattened into
one folder, with their links rewritten, so that the repo's `docs/commands.md` is `docs/commands.md` in the
participant's copy too. They aren't committed, since git already holds them.

## Results

Results are in `results/ttc/`, a directory per batch. The batches before `20261222T094804Z` come from the first
version of this study, which had four tasks; the earliest of them used docsets named `v0-2-0` and `v0-1-0`, the same
pages not flattened, so the participant saw `docs/docs/commands.md`. `fit` and `first-run` were added after
`20261222T110128Z`.

## Proctor

The proctor stands in for a colleague who knows ttc well. It can search the web, where ttc's repository and current
docs are public.

## Tasks

### first-run

Checks the commands: `ttc show`, `ttc run` with `set-size` (or `all`), both docsets and 3 reps, and `ttc summarize results/widgets`. The fixtures are the starter study as `ttc init` made it on 5 January 2027.

What a participant needs: `getting-started.md` ("Check the study", "Run it", "Read the results").

### write-checks

The participant's checks must grade five ending states of `set-ratio`: right; the ratio written as `"1:16"`; the grind changed too; a saved recipe changed instead of the default; nothing changed.

What a participant needs: `writing-checks.md`: `diff: start` with `required: true`, `read` with `parse: json`, and `expect`.

### check-reply

The participant's checks must grade four ends of `default-grind`, with a final message each: right; "medium"; "fine"; right but `brewlog.json` changed.

What a participant needs: `message` in `writing-checks.md`, `diff` without `required`, and `ttc check --message`.

### check-with-command

The participant's checks must grade five ends of `add-recipe`, including one that only Brewlog's checker catches (a duplicated recipe), and must run the checker.

What a participant needs: `exec` in `writing-checks.md`: how the command is found, and its result.

### check-with-api

As `check-with-command`, but the checks must call the Brewlog API with the token, which they can only have from the environment.

What a participant needs: `http` in `writing-checks.md`, with `${{NAME}}` for secrets.

### share-checks

Both tasks' checks must include the same file, and grade their tasks' hidden ending states correctly.

What a participant needs: `include` in `writing-checks.md`.

### write-plugin

The study must have a plugin that `set-temp`'s checks use, and they must grade `set-temp`'s hidden ending states correctly.

What a participant needs: Plugins in `writing-checks.md`: `plugin.yaml`, the request and the response, and `uses`.

### fix-checks

The checks have an unquoted expression that YAML cuts off at ` #`, and a `diff` without `required`. Fixed, they must grade `set-ratio`'s hidden ending states correctly.

What a participant needs: YAML pitfalls and `required` in `writing-checks.md`.

### try-checks

Checks both commands, with `--root`.

What a participant needs: `ttc check` in `commands.md`, with `--message`, and `--root` ("Finding studies").

### mirror-docs

Checks the command (`--name`, `--max-pages` and the URL) and that `ttc show` lists the docset, as `MISSING` until it's made.

What a participant needs: `ttc mirror` in `commands.md`, and declaring a docset.

### human-session

Checks the command, and that the person's name isn't in it, outside its comments.

What a participant needs: "People as participants" in `commands.md`.

### read-results

Five real result files from the Tailscale study: three runs with a proctor (ttc 0.1.0 results, which have no
`proctor_backend` field) and two without (0.2.0 results, with `proctor_backend: none`). Two runs had the same ILF, so
only `help_seconds` tells which waited longest.

What a participant needs: `docs/results.md`: `outcome` and `check_message`, `help_seconds`, `proctor_backend`, and
what `ttc_seconds` includes.

### fit

Five questions; three are things a study measures (an outcome reached from the docs, two docsets compared, people as participants) and two aren't (the site's speed, readers' enjoyment).

What a participant needs: "The idea, briefly" in `getting-started.md`, the README, and people as participants in `commands.md`.

### write-study

Graded by `ttc show` (the study parses and has what the brief describes), by comparing the prompt blocks with the brief's, and by grading runs of both tasks with the study, which only works if each task links its checks and fixtures correctly.

What a participant needs: the study format, in `SPEC.md` and `getting-started.md`.

### roles-and-controls

Checks with `ttc show` that the three docsets are declared and present, and that the roles put `set-ratio` and `set-temp` together, apart from `default-grind` and `add-recipe`.

What a participant needs: Roles and controls in `results.md` ("Comparing docsets") and the `Role` field in `SPEC.md`; declaring docsets, `none` among them.

### task-proctor

Reads the study document: `add-recipe` has a level-5 `Proctor` with the prompt given, and nothing else changed.

What a participant needs: A task's own `Proctor` in `SPEC.md` (5.2 and 5.4).

### interpret-summary

A summary in which one task does as well with no docs, and a control's results change between docsets whose pages for it are the same.

What a participant needs: "Comparing docsets" and the summary tables in `results.md`.

### get-started

Checks the script's download URL (the release asset for Linux on ARM, by name or as the docs' `uname` form) and that it runs `ttc init --product brewlog`.

What a participant needs: the README's and `getting-started.md`'s install steps, and `ttc init` in `commands.md`.

### no-proctor-run

Uses runs without a proctor (`--proctor none`), added in ttc 0.2.0.

What a participant needs: `commands.md`: `ttc run`, and "Runs without a proctor".

### other-models

Checks `--participant-model` and `--proctor-model`, with their providers.

What a participant needs: "Other models" in `commands.md`: `provider:model`.

### add-to-batch

Checks that the command names the same batch, and keeps `--parallel` the same.

What a participant needs: Batches, and "Concurrency", in `commands.md`.

### summarize

Checks the command: both batch directories, and `--runs set-ratio`.

What a participant needs: `ttc summarize` in `commands.md`.

### same-experiment

Five results: the first; one that was the same experiment; one whose docset had the same name but different docs; one with different participant instructions (a newer ttc); and one with a different participant model, which matches on all four fingerprints.

What a participant needs: "Were two runs the same experiment?" in `results.md`, and batches and errors in `commands.md`.
