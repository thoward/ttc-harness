# Changelog

All notable changes to `ttc` are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[semantic versioning](https://semver.org/). Until 1.0, a minor version may change the study format
or the result format; each entry says when it does.

## [0.1.0] - 2026-12-20

The first release: `ttc` as a single binary, replacing the earlier Python harness.

### Added

- `ttc show`, `ttc check`, `ttc run`, `ttc summarize` and `ttc version`.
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
- A Claude Code CLI backend, confining the participant to its working directory with file tools only,
  behind an interface that other backends can implement.
- An example study of Tailscale's policy-file docs: five tasks checked against Tailscale's live
  validate API, three docsets, and 45 runs of results.
- Documentation: getting started, writing checks, commands, and reading results.

### Changed, compared with the Python harness

- The participant's instructions no longer contradict themselves. The Python harness told the
  participant that the docs were its only source of truth and also to ask the expert, and
  participants resolved that by refusing correct answers from the expert. Its results, archived in
  `results/archive/python-harness-2026-12/`, aren't comparable with this version's.
- Docsets replace "docs conditions"; an ablated docset is just another directory of docs.
- The participant edits its starting files in place, instead of writing an answer file.
