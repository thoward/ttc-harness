# Contributing

This guide covers building `ttc` from source, how it's put together, and how to change it. To use
`ttc`, see the [README](README.md) and [docs/](docs/).

## Build and test

You need Go (the version in `go.mod`). From the repository root:

```sh
go build -o ttc ./cmd/ttc
go vet ./... && go test ./...
gofmt -l .                      # lists files that need formatting; should print nothing
```

Or install from source with `go install github.com/thoward/ttc-harness/cmd/ttc@latest`.

The tests don't call any model or external API. To try a change end to end, run a small study, such
as the one in [Getting started](docs/getting-started.md).

## How it fits together

```
cmd/ttc/                 the command line: flags and output
  starter/               the study ttc init writes (embedded in the binary)
internal/product/        loads a study: parses product.md, resolves and validates its files
internal/check/          checks files: loading, include, evaluation, plugins
internal/hujson/         JSON with comments and trailing commas
internal/study/          a run, a batch of runs, people's sessions, and the summary tables
  prompts/participant.md an agent participant's instructions (embedded in the binary)
  prompts/human.md       a person's instructions
  prompts/proctor.md     the proctor's instructions, if a study doesn't give its own
internal/agent/          runs the participant and proctor: the backends, and ttc's own file tools
internal/mirror/         ttc mirror: a docs website to a docset
SPEC.md                  the TTC Study Format: what a study must contain and what a run must do
products/                example studies
results/                 example studies' results
```

**Loading a study** (`internal/product`). `product.Load` reads `products/<id>/product.md` with a
small line-based parser (`parse.go`) that knows only the structural headings, the fields and the
`prompt` blocks, and treats everything else as prose. `resolve` then checks that every file a task
names exists and is inside the task's directory, and loads each task's checks file. All problems are
collected and reported together.

**Checks** (`internal/check`). `Load` reads a checks file, splices in `include`d files, and
validates every check: one action at most, ids unique, expressions compile, plugins exist and accept
their options. `Evaluate` runs the checks in order against a `Context` (the ending state's directory,
the starting state's directory and the final message), binding each check's result to its id and
evaluating its expectations. Expressions use [expr](https://expr-lang.org/), compiled without type
information so they're checked as they run. Plugins (`plugin.go`) are run as subprocesses with one
JSON request on standard input and one JSON response on standard output.

**A run** (`internal/study/run.go`). `Run`:

1. creates a temporary working directory, outside the repository, with `task.md`, the task's fixtures
   and the docset in `docs/`;
2. starts the participant with its instructions, confined to that directory with file tools only;
3. while the participant leaves a question in `question.txt`, asks the proctor (with web access and
   an empty working directory, so it can't see the study) and resumes the participant with the
   answer;
4. records TTC, effort, the transcript and the changed files, then evaluates the task's checks;
5. writes the result to its batch's directory, and deletes the working directory.

With a person as the participant (`Config.Human`, `human.go`), step 1 makes the directory where they
can find it and keeps it, and steps 2 and 3 are a terminal session: their questions go to the
proctor, or to a person proctoring, and `done` or `stuck` ends it. Everything after is the same.

`Batch` runs many of these, a few at a time, after a preflight check that every run's needs are met.
`StartBatch` (`manifest.go`) makes the batch's directory and `batch.json`. `Summarize` builds the
tables.

**Agents** (`internal/agent`). The participant and proctor run behind a small interface, `Backend`,
with capabilities (`read`, `search`, `write`, `web`) rather than any backend's tool names.
`Backends.For` turns a `provider:model` into a backend, one per provider, so a session continues
on the backend that started it. `ClaudeCLI` runs `claude -p` with `--tools` limited to the tools for the requested
capabilities, `--strict-mcp-config` and `--setting-sources ""` (so nothing configured on the machine
changes what the agent can do), and `--output-format stream-json`, from which it reads the steps, the
final message, token usage and the models that answered. Follow-up turns use `--resume`. Token
counts include cached input, so they measure what the model processed, not whether a cache was warm.

`Anthropic` (the Claude API, through the official Go SDK) and `OpenAICompatible` (raw HTTP to any
chat-completions API) run the tool loop themselves, with `ttc`'s own file tools (`files.go`):
`read_file`, `list_files`, `search_files` and `write_file`, each refusing any path outside the
working directory, including through `..` and symlinks. `Anthropic` gives the proctor Anthropic's
server-side web search and fetch tools; OpenAI-compatible services have no standard web tools, so
they can't proctor. Sessions are kept in memory, and the conversation only ever grows: earlier turns
are sent back unchanged. Their tests run against fake servers (`httptest`), so they spend nothing.

**Mirroring** (`internal/mirror`). Pages come from the sitemap, or by following links; each is the
site's `.md` version if it serves one, or else the page's `<main>` (or `<article>`, or `<body>`)
converted with html-to-markdown. Its test is a fake site.

## Making changes

**The format and the code change together.** `SPEC.md` defines what a study means. Any change to
what `ttc` accepts or how a run works needs the same change in `SPEC.md`, the docs, and the example
study if it's affected. A change that alters the meaning of an existing study needs a new format
version.

**The participant's instructions are part of the experiment.** Changing
`internal/study/prompts/participant.md` changes every result's
`inputs.participant_prompt_sha256`, and can change outcomes, so results from before and after aren't
comparable. Treat it like changing a study, and say so in the changelog.

**Adding a check action.** Add the field to `Check` and `item` in `internal/check/load.go`, add it to
`Action()` and `validate()`, implement it in `act()` in `evaluate.go`, and add tests to
`check_test.go`. Then document it in `SPEC.md` section 6 and `docs/writing-checks.md`.

**Adding a backend.** Implement `agent.Backend`: map each `Capability` to the backend's tools (or use
the file tools in `files.go`), confine file tools to `Request.Dir`, and report every tool call as a
`Step`, along with the usage and the models that answered. Then give it a provider name in
`Backends.For`. If its tools have other names than the CLI's, `participantPrompt` in
`internal/study/human.go` names them in the participant's instructions.

## The Tailscale example

`products/tailscale-policy/` is a full study. Third-party docs aren't committed, so make its docsets
before running it: `ttc mirror` fetches Tailscale's docs into `docsets/<date>/`, and the study's own
`tools/ablate` makes the `-ablated` copy described in `tools/ablate/ablation.json`.

```sh
ttc mirror --product tailscale-policy https://tailscale.com/docs/       # docsets/<today>; about 6 minutes
go run ./products/tailscale-policy/tools/ablate --docset <that date>   # fails if the docs changed under its edits
ttc run --product tailscale-policy --task all --docset <date>,<date>-ablated,none --reps 3
ttc summarize results/tailscale-policy/<that batch>
```

Its checks call Tailscale's validate API, which needs `TAILSCALE_API_KEY` (an API key for any tailnet:
the validate API never changes a tailnet's policy). When you rerun it, commit the results with the
commit that produced them, and say which in the commit message.

## Releasing

Releases are built by [GoReleaser](https://goreleaser.com/) in GitHub Actions
(`.github/workflows/release.yml`) when a version tag is pushed.

1. Add a section for the new version to `CHANGELOG.md`, `## [X.Y.Z] - YYYY-MM-DD`. Its text becomes
   the release notes, and the release fails if it's missing.
2. Commit, then tag and push: `git tag vX.Y.Z && git push origin vX.Y.Z`.

The workflow runs the tests, builds `ttc` for macOS, Linux and Windows, and publishes the archives
and `checksums.txt` as a GitHub release. To try the build locally without publishing anything:

```sh
go run github.com/goreleaser/goreleaser/v2@latest release --snapshot --clean   # builds into dist/
```

Versions follow [semantic versioning](https://semver.org/). Until 1.0, minor versions may change the
study format or the result format; the changelog says when they do.
