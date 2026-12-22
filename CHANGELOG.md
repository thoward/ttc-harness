# Changelog

All notable changes to `ttc` are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[semantic versioning](https://semver.org/). Until 1.0, a minor version may change the study format
or the result format; each entry says when it does.

## [Unreleased]

The study format changes: docset names may contain dots, and a `diff` check that isn't `required`
no longer fails when nothing changed.

### Changed

- A `diff` check that isn't `required` now gives an empty list when nothing changed, instead of
  failing the run, so a task whose answer is a reply can check that the participant left
  everything alone. A `required` one is unchanged: no changes is no attempt.
- The proctor now sees the run's earlier questions and its answers to them. Before, each question
  was a fresh call, so a proctor that was pushed back on could forget, and contradict, what it had
  said.
- The proctor is told that the participant reads its own copy of the docs, so a path it mentions
  (`docs/...`) may not be where the page is published.
- The SPEC recommends a product document that reads as a description of the product: customers
  first, then `Docsets` and `Proctor`, with notes about the study itself in other files, such as a
  `README.md`. The order was already free. `ttc init`'s starter study, the guide and the examples
  follow it.
- `proctor_prompt_sha256` now also covers what `ttc` sends the proctor with each question, so it
  differs from earlier results with the same proctor prompt.

### Added

- Docset names may contain dots, so a docset can be named for a version: `v0.2.0`.

### Fixed

- Checks: the same data now compares equal wherever it comes from. A file parsed as JSON, a
  `value` in the checks file and a literal in an expression all hold whole numbers the same way, so
  `config == expected` works when one came from JSON and the other from YAML. Before, it was always
  false. Found by `products/ttc`, a study of ttc's own docs.
- A task's fixtures are now copied whole, dotfiles included, as the SPEC says. Before, a dotfile
  below the top level (such as a `.gitkeep`) was left out of the working directory but not out of
  `diff`, so every run reported it as deleted. The fixtures' fingerprint now covers their dotfiles.
- A plugin used without `with` now gets an empty mapping of options, not `null`.

## [0.2.0] - 2026-12-21

The study format is unchanged. In results, `proctor_backend` may now be `none`.

### Added

- Runs without a proctor: `ttc run --proctor none`. The participant is told the docs are all it
  has, and questions it asks anyway count toward ILF but aren't answered. The instructions for runs
  with a proctor are unchanged.

### Fixed

- Release notes: GoReleaser now uses this changelog's section for the release.

## [0.1.0] - 2026-12-20

The first release: `ttc` as a single binary, replacing the earlier Python harness.

### Added

- `ttc init`, `ttc mirror`, `ttc show`, `ttc check`, `ttc run`, `ttc summarize` and `ttc version`.
- `ttc init` creates a starter study to edit.
- `ttc mirror` makes a docset from a docs website, preferring the site's own Markdown pages.
- The TTC Study Format, version 1 (`ttc-study/1`), specified in `SPEC.md`:
  - a study document, `product.md`: customers, use cases and their outcomes, and tasks, each with the
    exact prompt the participant receives;
  - one checks file per task, `<task-id>/checks.yaml`: actions (`read`, `message`, `diff`, `value`,
    `let`, `http`, `exec`) and expectations, with shared checks spliced in by `include`;
  - plugins (`ttc-plugin/1`): any program that reads a JSON request and returns a value, used by a
    check like a built-in action;
  - fixtures, the files a task starts with;
  - docsets, plain directories of documentation, any number per study, including an empty one.
- Measures that apply to people and agents alike: the outcome (`competent`, `wrong` or
  `no-answer`), ILF (questions asked), TTC (wall-clock time, including time waiting for help),
  and effort (steps and, for agents, tokens).
- The participant can give up by writing `stuck.txt`; a check marked `required` treats an unchanged
  starting state as no attempt.
- A result file per run with the outcome, what each check found, the files the participant changed,
  every question and answer, a full transcript, the models used, and SHA-256 fingerprints of every
  input.
- Batches: each `ttc run` writes its results to a directory of their own, with a `batch.json`
  describing it; `--batch` names a batch or adds to one. `ttc summarize` compares batches.
- Backends: the Claude Code CLI (the default), the Claude API, and OpenAI-compatible APIs (OpenAI,
  Gemini, Groq, Ollama and others), chosen with `provider:model`. Every backend confines the
  participant to its working directory with file tools only.
- People as participants: `ttc run --participant human` runs a task with a person at the terminal,
  timed and graded like an agent, with a model or a person answering their questions.
- An example study of Tailscale's policy-file docs: five tasks checked against Tailscale's live
  validate API, three docsets, and 45 runs of results.
- Documentation: getting started, writing checks, commands, and reading results.

### Planned

- Live environments: tasks that start from, and change, a running system.
- Statistics: confidence ranges, and whether two docsets really differ.

### Changed, compared with the Python harness

- The participant's instructions no longer contradict themselves. The Python harness told the
  participant that the docs were its only source of truth and also to ask the expert, and
  participants resolved that by refusing correct answers from the expert. Its results, archived in
  `results/archive/python-harness-2026-12/`, aren't comparable with this version's.
- Docsets replace "docs conditions"; an ablated docset is just another directory of docs.
- The participant edits its starting files in place, instead of writing an answer file.
