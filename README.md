# ttc

`ttc` tests whether documentation works. It gives a participant who has never seen a product a real
task and only the product's docs, and measures whether they get it done, how much help they need,
and how long and how much effort it takes.

The measures are **Time to Competency (TTC)** and **Independent Learning Factor (ILF)**, from
[Functional Documentation Testing](https://thoward37.me/blog/articles/functional-documentation-testing/)
(2018). `ttc` applies them to AI agents as participants, as described in
[Docs That Work for Agents (And How to Prove It)](https://thoward37.me/blog/articles/docs-that-work-for-agents-(and-how-to-prove-it)/)
(2026).

## Install

`ttc` is a single binary. On macOS or Linux:

```sh
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m); [ "$arch" = x86_64 ] && arch=amd64; [ "$arch" = aarch64 ] && arch=arm64
curl -fsSL "https://github.com/thoward/ttc-harness/releases/latest/download/ttc_${os}_${arch}.tar.gz" | tar -xz ttc
sudo mv ttc /usr/local/bin/
```

For Windows, and other details, see [Getting started](docs/getting-started.md#install-ttc). By
default `ttc` runs its agents with the [Claude Code CLI](https://claude.com/claude-code), which must
be installed and logged in; it can also run models through the Claude API and OpenAI-compatible
APIs ([other models](docs/commands.md#other-models)).

## How it works

1. **Starting state.** A participant gets a task, the files it starts with, and one set of docs (a
   **docset**).
2. **The participant works.** It reads the docs and changes files, in a sandbox with no shell and no
   web. When the docs fall short, it asks an expert, the **proctor**.
3. **Ending state.** It finishes, or gives up.
4. **Checks.** The task's checks decide whether what it left behind is right: not whether it looks
   right, but whether it does what was asked, against a live API if need be.

Run the same tasks with different docsets, such as your current docs, a draft, or none at all, and
compare:

- **Outcome**: `competent`, `wrong` or `no-answer`.
- **ILF**: questions asked of the expert. 0 means the docs were enough on their own.
- **TTC**: time to finish, including waiting for answers.
- **Effort**: steps taken and, for an agent, tokens used.

A study is a Markdown document that people can read (the product's customers, their use cases, the
tasks that test them, and the exact prompt for each), with a YAML file of checks per task. The
format is specified in [SPEC.md](SPEC.md). With the small study from
[Getting started](docs/getting-started.md):

```sh
ttc init                                            # create the starter study
ttc show      --product widgets                     # validate a study
ttc run       --product widgets --task all --docset 2027-01-05,none --reps 3
ttc summarize results/widgets
```

| Task / docset | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) | Steps (mean) | Tokens (k, mean) | Docs read (k chars, mean) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| set-size / 2027-01-05 | 3/3 | 0 | 0 | 0 | 6 | 5.0 | 23 | 0.4 |
| set-size / none | 0/3 | 0 | 3 | 3 | 22 | 7.7 | 43 | 0.1 |

`ttc mirror` makes a docset from a docs website, and people can take part too, at the terminal, for
a study whose results compare directly with agents' ([people](docs/commands.md#people-as-participants)).

## Documentation

- [Getting started](docs/getting-started.md): install, build a study, run it, read the results.
- [Writing checks](docs/writing-checks.md): everything a task's checks can do, and plugins.
- [Commands](docs/commands.md): every command and option.
- [Reading results](docs/results.md): the measures, the result files, and comparing docsets fairly.
- [The TTC Study Format](SPEC.md): the formal specification.
- [Changelog](CHANGELOG.md).

## Example: Tailscale

[`products/tailscale-policy/`](products/tailscale-policy/) is the study from the blog post: five
tasks, each a change to a tailnet policy file, checked against Tailscale's live validate API. Three
use features Tailscale shipped after the participant model's training cutoff, and two are controls.
It runs each with Tailscale's published docs, the same docs with the new features removed, and no
docs. Its results are in [`results/tailscale-policy/`](results/tailscale-policy/), and
[CONTRIBUTING.md](CONTRIBUTING.md#the-tailscale-example) explains how to rerun it.

## Limitations

- **Small samples.** The example runs three times per task and docset, with one participant model.
  Treat its numbers as illustrating the method, and rerun before trusting any specific one.
- **The participant's instructions are part of the experiment.** Changing them can change results,
  so each result records their fingerprint. The earlier Python version's instructions contradicted
  themselves, and its archived results aren't comparable (see the [changelog](CHANGELOG.md)).
- **The proctor can be wrong**, as a real expert can. `ttc` records what it said; it doesn't correct
  it.
- **A participant that already knows the product hides gaps in the docs.** That's why the example's
  main tasks use features newer than the model, and why an empty docset is worth including.
- **Checks only see what they're written to see.** A check that's too lenient passes wrong work;
  try your checks on a few wrong answers with `ttc check` before running a study.
- **Participants work with files.** A task's outcome has to show up in files or in the participant's
  final message. Tasks that change a running system aren't supported yet.

## Planned

- **Live environments.** Tasks whose starting state is a running system (a service, a database, a
  cloud account) that the participant changes, with checks that inspect it afterward.
- **Statistics.** Confidence ranges for each measure, and a test of whether two docsets really
  differ, so small samples aren't over-read.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for building from source, how `ttc` is put together, and
releasing.

## License

MIT. See [LICENSE](LICENSE).
