# Getting started

This guide installs `ttc`, builds a small study from scratch, runs it, and reads the results. It
takes about fifteen minutes.

## What you need

- **`ttc`**, installed below.
- **The [Claude Code CLI](https://claude.com/claude-code)**, installed and logged in: `claude` must
  be on your `PATH`. `ttc` uses it to run the participant (the agent doing the task) and the proctor
  (the expert it can ask).

## Install `ttc`

`ttc` is a single binary with no other dependencies. Download it from the
[latest release](https://github.com/thoward/ttc-harness/releases/latest).

On macOS or Linux:

```sh
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m); [ "$arch" = x86_64 ] && arch=amd64; [ "$arch" = aarch64 ] && arch=arm64
curl -fsSL "https://github.com/thoward/ttc-harness/releases/latest/download/ttc_${os}_${arch}.tar.gz" | tar -xz ttc
sudo mv ttc /usr/local/bin/
ttc version
```

On Windows, download `ttc_windows_amd64.zip`, unzip it, and put `ttc.exe` somewhere on your `PATH`.

Each release includes `checksums.txt`, with the SHA-256 of every archive.

On macOS, a binary downloaded with a browser (rather than `curl`) is quarantined, and macOS will
refuse to run it. To allow it, run `xattr -d com.apple.quarantine ttc`.

## The idea, briefly

A study asks: can someone who has never used a product reach a real outcome using only its docs?

1. **Starting state.** A participant gets a task, some starting files (the task's **fixtures**) and
   a set of docs (a **docset**).
2. **The participant works.** It reads the docs and changes files. When the docs fall short, it
   asks an expert, the **proctor**, and each question counts.
3. **Ending state.** It finishes, or gives up.
4. **Checks.** The task's **checks** decide whether what it left behind is right.

Run the same task with different docsets and compare the outcomes. The participant, the task and
the proctor are the same each time, so the differences come from the docs.

## Build a study

You'll test the docs of "Widgets," a made-up product. Because it's made up, the participant can't
already know it; whatever it gets right, it learned from the docs.

A study is a directory under `products/`. (`ttc init` writes this whole study for you, with
today's date as the docset's name, if you'd rather read it than type it.) Make one:

```sh
mkdir -p my-studies/products/widgets && cd my-studies
mkdir -p products/widgets/set-size/fixtures products/widgets/docsets/2027-01-05 products/widgets/docsets/none
```

### The study document

`products/widgets/product.md` describes the study: who the product's customers are, what they need
to do, and the tasks that test it. People read it; `ttc` reads its headings, its few **bold
fields**, and its `prompt` blocks, and ignores everything else.

````markdown
# Product: Widgets

- **Format:** ttc-study/1

Widgets are configured with a `widget.json` file.

## Customer: A widget builder {#builder}

Builds their team's dashboards out of widgets.

### Use case: Resize a widget {#resize}

- **Outcome:** The widget's configuration makes it the size the user asked for.

#### Task: set-size

- **Fixtures:** [set-size/fixtures/](set-size/fixtures/)
- **Checks:** [set-size/checks.yaml](set-size/checks.yaml)

```prompt
Make our widget size 3. Its configuration is `widget.json`.
```

## Docsets

### Docset: 2027-01-05

The Widgets configuration reference, as published on 5 January 2027.

### Docset: none

No docs, to measure what the participant knows already.

## Proctor

```prompt
You are an expert on Widgets, answering a colleague's question. Answer directly and briefly.
```
````

The parts that matter:

- **Customer → Use case → Task** is the chain from customers to the tasks that test them. The
  **Outcome** says what success looks like in words; the checks say it precisely.
- The task's **`prompt`** block is exactly what the participant receives. Write it as a real user
  would ask, without hinting at the answer or that it's a test.
- **Docsets** names each set of docs a run can use. `none` is an empty one: it shows what the
  participant can do without docs.
- **Proctor** is the expert's instructions. The proctor has its own knowledge and the web, but never
  sees your checks.

Write it as a description of the product and its customers, much like a product manager's. Notes about
the study itself, such as why a task exists or what a right answer looks like, can go in a README
beside it.

The headings and fields have fixed forms, and `ttc` rejects a document that gets them wrong, with a
message saying what and where. The full rules are in the [TTC Study Format](../SPEC.md), section 5.

### The starting state

The task's fixtures are the files the participant starts with. Create
`products/widgets/set-size/fixtures/widget.json`:

```json
{
  "name": "front-door",
  "geometry": {"span": 1}
}
```

### The checks

`products/widgets/set-size/checks.yaml` says what must be true when the participant is done:

```yaml
format: ttc-study/1
checks:
  - id: changes
    diff: start
    required: true
  - id: widget
    read: widget.json
    parse: json
    expect:
      - that: 'widget.geometry?.span == 3'
        else: 'the span is {{ widget.geometry?.span }}, not 3'
      - that: 'widget.name == "front-door"'
        else: 'the name changed to {{ widget.name }}'
```

The first check compares the ending state with the starting state. It's `required`, so if the
participant changed nothing, that counts as no attempt rather than a wrong answer. The second reads
`widget.json` and expects the span to be 3 and the name untouched.
[Writing checks](writing-checks.md) covers everything checks can do.

### The docs

A docset is a directory of documentation, in any format the participant can read. Create
`products/widgets/docsets/2027-01-05/configuration.md`:

```markdown
# Configuring a widget

A widget reads its settings from `widget.json`.

| Key | Type | Meaning |
|---|---|---|
| `name` | string | The widget's name. |
| `geometry.span` | integer, 1 to 12 | The widget's size, in grid units. |
| `geometry.anchor` | `"start"` or `"end"` | Which edge the widget sticks to. Default `"start"`. |

To make a widget bigger, raise `geometry.span`.
```

`docsets/none/` stays empty. (If you keep studies in git, put an empty `.gitkeep` file in it: git
doesn't keep empty directories, and files starting with `.` aren't part of a docset.)

## Check the study

From `my-studies/`:

```sh
ttc show --product widgets
```

```
Widgets (widgets)
  customer builder: A widget builder
    use case resize: Resize a widget
      outcome: The widget's configuration makes it the size the user asked for.
      task set-size: 2 checks in set-size/checks.yaml
  docsets:
    2027-01-05 present  The Widgets configuration reference, as published on 5 January 2027.
    none       present  No docs, to measure what the participant knows already.
```

Before spending runs, try the checks on a directory of your own, with a mistake in it:

```sh
mkdir try && echo '{"name": "front-door", "geometry": {"span": "3"}}' > try/widget.json
ttc check --product widgets --task set-size try
```

```
  ok    changes
  FAIL  widget: the span is "3", not 3
wrong: the span is "3", not 3
```

## Run it

Run the task three times with each docset:

```sh
ttc run --product widgets --task set-size --docset 2027-01-05,none --reps 3
```

```
batch 20270105T142233Z: 6 runs -> results/widgets/20270105T142233Z
set-size                 2027-01-05         rep 2  competent  TTC=   6s ILF=0 steps= 5 tokens= 23k  widgets__set-size__2027-01-05__f7002a90
set-size                 2027-01-05         rep 1  competent  TTC=   6s ILF=0 steps= 5 tokens= 23k  widgets__set-size__2027-01-05__8c42d545
set-size                 2027-01-05         rep 3  competent  TTC=   5s ILF=0 steps= 5 tokens= 23k  widgets__set-size__2027-01-05__5e98ac13
set-size                 none               rep 1  no-answer  TTC=  24s ILF=1 steps= 7 tokens= 40k  widgets__set-size__none__acabcdf8
set-size                 none               rep 3  no-answer  TTC=  17s ILF=1 steps= 7 tokens= 44k  widgets__set-size__none__bf3d8ec9
set-size                 none               rep 2  no-answer  TTC=  24s ILF=1 steps= 9 tokens= 46k  widgets__set-size__none__c5a792cd
```

Each run gets a fresh, empty working directory outside your study, holding the task, the fixtures
and the docset, and nothing else. The participant can read, search and write files there, and
that's all: no shell, no web.

## Read the results

```sh
ttc summarize results/widgets
```

| Task / docset | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) | Steps (mean) | Tokens (k, mean) | Docs read (k chars, mean) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| set-size / 2027-01-05 | 3/3 | 0 | 0 | 0 | 6 | 5.0 | 23 | 0.4 |
| set-size / none | 0/3 | 0 | 3 | 3 | 22 | 7.7 | 43 | 0.1 |

With the docs, every run got it right in about 6 seconds without asking anything. Without them,
every run asked the expert. The expert didn't know a made-up product either, so each participant gave up.
Its reason is in the result file:

```
the participant gave up: Blocked: I have not changed widget.json. ... There is no docs/
directory, and no schema ... that defines the field.
```

What the columns mean:

- **Competent**: runs whose checks all passed.
- **Wrong**: runs that ended with a check failing.
- **No answer**: runs where the participant gave up, or changed nothing.
- **ILF** (Independent Learning Factor): questions asked of the expert. Fewer means the docs carried
  more of the load.
- **TTC** (Time to Competency): how long a run took, including waiting for the expert.
- **Steps** and **tokens**: how much work the participant did, counted rather than timed.

Each `ttc run` is a batch, with its own directory under `results/widgets/`, so later runs don't mix
with these; `ttc summarize results/widgets` reads them all, a row per batch. Every run's full record
is in `results/widgets/<batch>/<run-id>.json`: what each check found, the files the
participant changed, every question and answer, and every step. [Reading results](results.md)
explains it all.

## Next

- [Writing checks](writing-checks.md): every kind of check, and plugins for the rest.
- [Commands](commands.md): every command and option.
- [Reading results](results.md): the result files and how to compare docsets.
- [`products/tailscale-policy/`](../products/tailscale-policy/): a full study of real docs, with five
  tasks checked against Tailscale's live API.
