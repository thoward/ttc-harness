# Reading results

`ttc run` writes one JSON file per run, `results/<product>/<batch>/<run-id>.json`, beside the
batch's `batch.json` ([batches](commands.md#ttc-run)). `ttc summarize` turns a directory of them
into tables. This page explains both, and how to compare docsets fairly.

## The measures

| Measure | What it is | Read it as |
|---|---|---|
| **Outcome** | `competent`, `wrong` or `no-answer` | Did the participant get there? |
| **ILF** (Independent Learning Factor) | how many questions the participant asked the proctor | How much the docs left out. 0 means the docs were enough on their own. |
| **TTC** (Time to Competency) | wall-clock seconds from getting the task to finishing, including time waiting for the proctor | How long it took. |
| **Steps** | the participant's actions: each file read, search or write | How much work it took, independent of speed. |
| **Tokens** | everything the participant's model read and wrote, across the run | Also how much work it took, for an agent. |
| **Docs read** | characters of documentation the participant read | How much of the docs it needed. |

`ttc` can count an agent's steps, tokens and docs read, but not a person's, so for people the
summary shows `–`, and those fields in their results are 0.

The outcomes:

- **competent**: every check passed.
- **wrong**: the participant finished, and a check failed.
- **no-answer**: the participant gave up (it wrote `stuck.txt`), or made no attempt (for example,
  it changed nothing, when the task's checks require a change).

The same measures apply to people and agents, so a study of either can be compared with the
other. Agents are far faster, so compare TTC within a participant, not across them. ILF and the
outcomes compare directly.

The proctor's own work is not counted in steps or tokens. Help is measured by ILF, and counting
the proctor's work too would count the help twice. TTC does include the time spent waiting for its
answers, as it would in a study of people, and each result records that time separately.

## The summary tables

```sh
ttc summarize results/widgets
```

| Task / docset | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) | Steps (mean) | Tokens (k, mean) | Docs read (k chars, mean) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| set-size / 2027-01-05 | 3/3 | 0 | 0 | 0 | 6 | 5.0 | 23 | 0.4 |
| set-size / none | 0/3 | 0 | 3 | 3 | 22 | 7.7 | 43 | 0.1 |

There's a row for each task with each docset. ILF is the total across that row's runs, and the
other measures are means. If the study gives tasks roles (in the Tailscale study, `new feature` and
`control`), a second table groups the rows by role. `--runs <task>` adds a table with one row per run
of that task. Results from more than one batch get a row per batch, and people's results a row of
their own.

## Comparing docsets

The point of a study is a comparison: the same task, the same participant, the same proctor, with
different docs. To keep it fair:

- **Hold everything else fixed.** Use the same models (`--participant-model`, `--proctor-model`)
  and the same `--parallel`, on the same machine, for everything you compare.
- **Run more than once.** Agents vary from run to run. Three runs per task and docset is a minimum;
  more if the differences are small.
- **Look at ILF and the outcome first.** They are the least noisy. TTC and tokens show how much
  harder the work was.
- **Include controls.** Tasks the docs changes shouldn't affect (the Tailscale study's `control`
  tasks) should show the same results with every docset. If they don't, something other than the
  docs changed.
- **Include an empty docset.** A `none` docset shows what the participant can do from what it
  already knows. If it does as well without the docs as with them, that task can't tell you much
  about the docs.

## Result files

Each result is a JSON object. Its fields:

| Field | Value |
|---|---|
| `run_id` | `<product>__<task>__<docset>__<random>` |
| `batch_id` | the batch the run was part of |
| `ttc_version` | the version of `ttc` that made it |
| `participant` | `agent` or `human` |
| `participant_id` | a person's pseudonym, if given |
| `product`, `customer`, `use_case`, `task`, `role`, `docset` | which part of the study the run was |
| `outcome` | `competent`, `wrong` or `no-answer` |
| `competent` | `true` if the outcome is `competent` |
| `check_message` | the outcome's message: which check failed and why, or why the participant gave up |
| `checks` | each check that ran, in order: its id, whether it passed, and its message if not |
| `changes` | each file the participant added, modified or deleted, with the content of added and modified files |
| `final_participant_message` | the participant's last message: usually its summary of what it did |
| `ttc_seconds` | TTC |
| `help_seconds` | the part of TTC spent waiting for the proctor |
| `ilf` | the number of questions asked |
| `max_help_rounds` | the most questions the run would answer (5); questions past it still count toward ILF |
| `effort` | `steps`, `tokens`, `input_tokens`, `output_tokens`, `turns` (model responses), `docs_chars_read` |
| `qa` | each question the participant asked, and the proctor's answer |
| `transcript` | everything the participant did, in order (below) |
| `backend`, `proctor_backend` | how the participant and the proctor were run: `claude-cli`, `anthropic`, `gemini` and so on, or `human`; `proctor_backend` is `none` for a run without a proctor |
| `participant_model`, `proctor_model` | the models requested |
| `participant_models_reported` | the models the backend reports actually answering |
| `proctor_tokens` | the proctor's tokens; not part of the measures |
| `cost_usd` | the backend's own usage estimate for the participant and proctor, in API-price dollars; not part of the measures |
| `started_at` | when the run started (UTC) |
| `concurrent_runs` | how many runs were executing at once |
| `inputs` | SHA-256 fingerprints of the docset, the task (its prompt and fixtures), the participant's instructions, and the proctor's prompt with what `ttc` adds to each question |

Each `transcript` entry is one of:

- a tool call: `tool` (the backend's name for it, such as `Read` or `read_file`), `kind` (`read`, `search` or
  `write`), the `path` it acted on, its `input`, and `result_chars`, the size of what it got back;
- something the participant said: `said`;
- a question and its answer: `asked` and `expert`.

## Were two runs the same experiment?

The `inputs` fingerprints answer that. Two results with the same four fingerprints and the same
models gave the participant exactly the same docs, task, instructions and proctor. If a docset's
fingerprint differs, its docs changed in between: a re-fetched docs site, for example. If
`participant_prompt_sha256` differs, the runs used different versions of `ttc`, whose instructions
to the participant changed. If `proctor_prompt_sha256` differs, the study's proctor prompt changed,
or what `ttc` sends the proctor with each question did. Any of these can change results, so compare
such runs with care.
