# Commands

```
ttc init        [--product widgets]
ttc mirror      --product <id> [--name <docset>] <docs-url>
ttc show        --product <id>
ttc check       --product <id> --task <id> [--message <file>] <dir>
ttc run         --product <id> --task <ids|all> --docset <names> [options]
ttc summarize   <results-dir>... [--runs <task>]
ttc version
ttc help
```

Lists of ids or names are comma-separated, without spaces: `--docset 2027-01-05,none`.

## Finding studies

`mirror`, `show`, `check` and `run` load the study at `products/<id>/` under the current directory. To work
from somewhere else, pass `--root <dir>`, the directory that holds `products/`.

Loading a study validates all of it: `product.md`, every checks file and every plugin. If anything
is wrong, the command stops and lists every problem it found, with where.

## `ttc init`

```sh
ttc init
ttc init --product my-docs
```

Creates a small starter study at `products/<id>/` (`widgets` by default): the study in
[Getting started](getting-started.md), with one task, a docset of its docs named for today's date,
and an empty `none` docset. Edit it into your own. It won't overwrite a study that exists.

## `ttc mirror`

```sh
ttc mirror --product tailscale-policy https://tailscale.com/docs/
ttc mirror --product my-docs --name 2027-01-05-beta --max-pages 200 https://docs.example.com/beta/
```

Makes a docset from a docs website: every page under the URL, saved as Markdown in
`docsets/<name>/`, named for today's date unless you give `--name`. Then declare the docset in
`product.md`; `ttc mirror` prints the section to add if it isn't there.

It finds the pages from the site's sitemap, or, if there isn't one, by following links from the
URL. For each page it saves the site's own Markdown version where there is one (many docs sites
serve one at the page's URL plus `.md`, for agents), and otherwise converts the page's main content
from HTML, leaving out the site's navigation where the page marks it. It follows the site's
`robots.txt`, fetches one page at a time, and pauses between requests. A `.mirrored` file in the
docset records where and when the pages came from, and how each was got; participants don't see it.

| Option | Default | Meaning |
|---|---|---|
| `--name <docset>` | today's date | the docset's name |
| `--sitemap <url>` | `<site>/sitemap.xml` | the sitemap to read |
| `--pause <duration>` | `500ms` | the pause between requests |
| `--max-pages <n>` | no limit | stop after this many pages |

Mirrored docs are the site's content, not yours: think before committing them to a public
repository. Check a mirror before you use it, too: a page converted from HTML can carry leftovers
of the site's layout.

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
| `--out <dir>` | `results/<product>` | where batches of results go |
| `--batch <name>` | the time it starts | name the batch, or add to a batch with this name |
| `--participant-model <model>` | `claude-haiku-5-5` | the participant's model ([other models](#other-models)) |
| `--proctor-model <model>` | `claude-haiku-5-5` | the proctor's model |
| `--proctor none` | `agent` | no one answers questions ([no proctor](#runs-without-a-proctor)) |
| `--participant human` | `agent` | a person takes part ([people](#people-as-participants)) |

Before starting any run, `ttc` checks that everything the checks need is there (such as the
environment variables their API calls use) and that every docset exists. If not, it stops without
spending anything.

**What a run does.** It creates a fresh, temporary working directory outside your study holding
`task.md` (the task's prompt), the task's fixtures, and the docset in `docs/`. It starts the
participant there, able to read, search and write files in that directory and nothing else. If the
participant writes a question to `question.txt`, `ttc` asks the proctor and passes the answer back.
The proctor sees the run's earlier questions and its answers to them, so it can build on what it
said, and is told that paths the participant mentions are in its own copy of the docs. At most 5 questions are answered in a run; any more still count toward ILF. When the participant
stops, the task's checks run against what it left, and the result is written to
`<out>/<batch>/<run-id>.json`. The working directory is then deleted.

**Batches.** Each `ttc run` is a batch: its results go in their own directory under `--out`, named
for the time it started (such as `20270105T142233Z`), with a `batch.json` recording what was run,
with which models and which version of `ttc`, and how many runs finished or errored. Rerunning
doesn't mix new results with old ones. `--batch <name>` names the batch instead; running again with
the same name adds to it, for runs made one at a time.

**Output.** A single run (one task, one docset, one rep) prints its progress as it goes:

```
[widgets__set-size__2027-01-05__8c42d545] starting participant (docset=2027-01-05, model=claude-haiku-5-5)
[widgets__set-size__2027-01-05__8c42d545] COMPETENT: all 2 checks pass
[widgets__set-size__2027-01-05__8c42d545] TTC=6s  ILF=0  steps=5  tokens=23267  docs_chars_read=444
```

More than one prints a line per run as each finishes:

```
batch 20270105T142233Z: 6 runs -> results/widgets/20270105T142233Z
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

## Other models

`--participant-model` and `--proctor-model` take a model as `provider:model`. A model with no
provider runs on the Claude Code CLI, as all the examples here do.

| Provider | Runs models through | Needs |
|---|---|---|
| (none), `claude-cli` | the Claude Code CLI, `claude -p` | `claude` installed and logged in |
| `anthropic` | the Claude API | `ant auth login`, or `ANTHROPIC_API_KEY` |
| `openai` | OpenAI's API | `OPENAI_API_KEY` |
| `gemini` | Gemini's OpenAI-compatible API | `GEMINI_API_KEY` |
| `groq` | Groq's API | `GROQ_API_KEY` |
| `ollama` | a local Ollama server, at `localhost:11434` | Ollama running |
| `openai-compatible` | any other service with OpenAI's chat completions API and function calling | `OPENAI_BASE_URL`, and `OPENAI_API_KEY` if it needs one |

```sh
ttc run --product widgets --task all --docset 2027-01-05 --participant-model gemini:gemini-2.5-flash
ttc run --product widgets --task all --docset 2027-01-05 --participant-model anthropic:claude-sonnet-5-5 --proctor-model anthropic:claude-haiku-5-5
```

Models run through an API get `ttc`'s own tools, which do what the Claude Code CLI's do: read,
search and list files in the working directory, and write files there, and nothing outside it. The
proctor searches the web, so it needs `claude-cli` or `anthropic`, whose web tools `ttc` can use.

A study pins its models. If a model declines to answer, or its reply is cut off, the run errors; it
isn't handed to another model. Different backends give the participant different tools, and so
different instructions: compare runs made with the same provider and model.

## Runs without a proctor

```sh
ttc run --product widgets --task all --docset 2027-01-05,none --reps 3 --proctor none
```

Normally a participant that can't find something in the docs asks the proctor, and a good proctor
can cover for weak docs: the participant still succeeds, and the gap shows up only as questions
and time. With `--proctor none`, no one answers. The participant is told the docs are all it has,
and to give up (`stuck.txt`) if they aren't enough, so a gap in the docs shows up as a failure. A
question it asks anyway still counts toward ILF, and is recorded as not answered.

The participant's instructions differ from a run with a proctor, so compare runs without a proctor
with each other. Results record `proctor_backend: none`.

## People as participants

```sh
ttc run --product widgets --task set-size --docset 2027-01-05 --participant human --participant-id p07 --batch pilot
```

A person takes part at the terminal. `ttc` makes their working directory, under `ttc-work/` (or
`--workdir`), with the same `task.md`, fixtures and `docs/` an agent gets, and keeps it afterward.
It prints instructions, and starts the clock when they press Enter. They work in whatever editor
they like, and:

- ask the expert a question by typing it at the `>` prompt;
- type `done` when they've done the task, with a sentence on what they did, if they like;
- type `stuck` if they can't, and say why.

The task's checks then grade what they left, as for an agent. The proctor model answers their
questions, unless you add `--proctor human`: then a person answers at the same terminal, typing
the answer and then a line with only a period.

A person does one task with one docset at a time. Give each person a pseudonym with
`--participant-id` (never their name), and use the same `--batch` for the whole study, so their
runs summarize together. People's steps, tokens and docs read aren't observed, so the summary shows
them as `–`, and keeps people's rows apart from agents'.

## `ttc summarize`

```sh
ttc summarize results/widgets
ttc summarize results/tailscale-policy --runs node-sharing-receive
ttc summarize results/widgets/20270105T142233Z results/widgets/20270112T091500Z
```

Prints Markdown tables of every result in the directories you give, including in batch
subdirectories. Results from different batches are kept apart, a row for each, so you can compare
two batches; to look at one, give its directory. The tables have:

- one row per task and docset;
- one row per task role and docset, if the study gives tasks roles (such as `new feature` and
  `control`);
- with `--runs <task>`, one row per run of that task.

[Reading results](results.md) explains the columns.

## `ttc version`

Prints the version.
