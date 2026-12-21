# Commands

```
ttc show        --product <id>
ttc check       --product <id> --task <id> [--message <file>] <dir>
ttc run         --product <id> --task <ids|all> --docset <names> [options]
ttc summarize   <results-dir> [--runs <task>]
ttc version
ttc help
```

Lists of ids or names are comma-separated, without spaces: `--docset 2027-01-05,none`.

## Finding studies

`show`, `check` and `run` load the study at `products/<id>/` under the current directory. To work
from somewhere else, pass `--root <dir>`, the directory that holds `products/`.

Loading a study validates all of it: `product.md`, every checks file and every plugin. If anything
is wrong, the command stops and lists every problem it found, with where.

## `ttc show`

```sh
ttc show --product widgets
```

Validates the study and prints what `ttc` understood from it: customers, use cases, outcomes,
tasks (with their role, if any, and how many checks each has), and docsets, with each marked
`present` or `MISSING`. Use it after editing a study, before running anything.

## `ttc check`

```sh
ttc check --product widgets --task set-size path/to/a/directory
ttc check --product widgets --task set-size --message reply.txt path/to/a/directory
```

Runs one task's checks against a directory, as if a participant had left it behind, and prints what
each check found and the outcome. The directory is compared with the task's fixtures, as a run's
working directory would be.

| Option | Meaning |
|---|---|
| `--task <id>` | the task whose checks to run. Required. |
| `--message <file>` | a file to use as the participant's final message, for checks that read it |

The exit status is 0 if the outcome is `competent`, and 1 otherwise. Checks that call an API or run
a command really do, so `check` needs whatever they need (environment variables, for example).

## `ttc run`

```sh
ttc run --product widgets --task set-size --docset 2027-01-05
ttc run --product widgets --task all --docset 2027-01-05,none --reps 3
```

Runs tasks with docsets: every task you name, with every docset you name, `--reps` times each.

| Option | Default | Meaning |
|---|---|---|
| `--task <ids>` | (required) | task ids, or `all` |
| `--docset <names>` | (required) | docset names, from the study's `Docsets` section |
| `--reps <n>` | 1 | runs of each task with each docset |
| `--parallel <n>` | 3 | runs at a time |
| `--out <dir>` | `results/<product>` | where result files go |
| `--participant-model <model>` | `claude-haiku-5-5` | the participant's model |
| `--proctor-model <model>` | `claude-haiku-5-5` | the proctor's model |

Before starting any run, `ttc` checks that everything the checks need is there (such as the
environment variables their API calls use) and that every docset exists. If not, it stops without
spending anything.

**What a run does.** It creates a fresh, temporary working directory outside your study holding
`task.md` (the task's prompt), the task's fixtures, and the docset in `docs/`. It starts the
participant there, able to read, search and write files in that directory and nothing else. If the
participant writes a question to `question.txt`, `ttc` asks the proctor and passes the answer back.
At most 5 questions are answered in a run; any more still count toward ILF. When the participant
stops, the task's checks run against what it left, and the result is written to
`<out>/<run-id>.json`. The working directory is then deleted.

**Output.** A single run (one task, one docset, one rep) prints its progress as it goes:

```
[widgets__set-size__2027-01-05__8c42d545] starting participant (docset=2027-01-05, model=claude-haiku-5-5)
[widgets__set-size__2027-01-05__8c42d545] COMPETENT: all 2 checks pass
[widgets__set-size__2027-01-05__8c42d545] TTC=6s  ILF=0  steps=5  tokens=23267  docs_chars_read=444
```

More than one prints a line per run as each finishes:

```
6 runs -> results/widgets
set-size                 2027-01-05         rep 2  competent  TTC=   6s ILF=0 steps= 5 tokens= 23k  widgets__set-size__2027-01-05__f7002a90
```

**Models.** Models are pinned, so reruns use the same ones. Each result records the model the
backend reports actually answering, as well as the one requested. Keep the participant's model the
same across everything you want to compare.

**Concurrency.** Runs at the same time share your machine and your account's rate limits, which can
slow them down, and that shows up in TTC. Each result records how many runs were executing at once.
Compare runs made with the same `--parallel`.

**Errors.** If a run fails for a reason that has nothing to do with the participant (the agent
backend crashed, a checks API was unreachable), no result is written and it isn't retried; with
several runs, it's reported as an `ERROR` line and the others carry on. `ttc run` exits with 1 if
any run errored. Ctrl-C stops the runs in progress.

**Cost.** Runs use your Claude account. As a guide, the six runs of the
[getting-started](getting-started.md) study cost about $0.04 in total, and the 45 runs of the
Tailscale study about $0.94.

## `ttc summarize`

```sh
ttc summarize results/widgets
ttc summarize results/tailscale-policy --runs node-sharing-receive
```

Prints Markdown tables of every result in a directory:

- one row per task and docset;
- one row per task role and docset, if the study gives tasks roles (such as `new feature` and
  `control`);
- with `--runs <task>`, one row per run of that task.

[Reading results](results.md) explains the columns.

## `ttc version`

Prints the version.
