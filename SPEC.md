# TTC Study Format, version 1

**Format identifier:** `ttc-study/1`
**Status:** draft
**Reference processor:** `ttc` (this repository)

## 1. Introduction

A TTC study measures whether documentation gets a participant to a verified outcome: whether the
participant gets there (competency), how long that takes (Time to Competency, TTC) and with how much
effort, and how often they need help (Independent Learning Factor, ILF). A participant may be a
person or an agent. The measures are defined the same way for both, so that studies of people and
of agents can be compared: an agent is far faster than a person, but its competency, its ILF and
the shape of its effort mean the same things. This document specifies how a study is written down,
so that a study can be read by people, checked by tools, and run by any conforming processor with
the same meaning.

A study has three kinds of file:

- a **product document** (`product.md`): Markdown that people read top to bottom. It declares the
  product, its customers, their use cases and outcomes, and the tasks that test those outcomes,
  including the exact prompt each task gives the participant;
- **checks files** (YAML): for each task, what must be true once the participant is done;
- **fixtures**, **docsets** and **plugins**: plain files and directories that those refer to.

A task reads like a behavior-driven test. *Given* a starting state and a docset, *when* the
participant does the task, *then* its checks hold. The product document states the given and the
when, in prose and in the prompt; the checks file states the then.

The format sits between two failure modes. Free-form Markdown is pleasant to write but forces a
processor to guess, and guesses break. A fully structured format is easy to process but hides the
argument a study makes. So the product document is Markdown with a small, fixed set of structural
elements, and everything else in it is prose; the checks, which are configuration rather than
argument, are YAML. What the built-in checks can't express, plugins can (section 7).

## 2. Conventions

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT",
"RECOMMENDED", "NOT RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as
described in BCP 14 [RFC 2119] [RFC 8174] when, and only when, they appear in all capitals, as
shown here.

**Processor**: software that reads a study, such as a validator or a runner. A conforming
processor MUST reject (refuse to run, and report) any study that violates a MUST in this document,
unless the requirement says otherwise.

**Identifier**: a string matching `^[a-z0-9][a-z0-9-]*$`.

**Path**: a relative path using `/` as the separator, resolved against the product directory
unless this document says otherwise. A path MUST NOT be absolute and MUST NOT leave the product
directory.

## 3. Terminology

**Product**: the thing whose documentation is being tested.
**Customer**: a kind of person the product serves.
**Use case**: something a customer needs to do with the product.
**Outcome**: the observable result of a use case done correctly.
**Task**: a concrete exercise, given to a participant, whose ending state shows whether the outcome happened.
**Participant**: the person or agent doing the task.
**Proctor**: the expert the participant may ask for help. Each question is one ILF.
**Starting state**: what the participant begins with: the task, its input fixtures and a docset.
**Ending state**: what a run leaves behind: the participant's working directory, and its final
message. The participant may have added, changed or removed anything in it.
**Check**: one entry in a task's checks file: an optional action that examines the ending state
(or the results of earlier checks) and names its result, and optional expectations about it.
Checks compare the ending state, the actual, with what it should be, the expected.
**Fixture**: a fixed asset a test uses. **Input fixtures** set up the starting state. **Output
fixtures** are ending states with known outcomes, used to test a task's checks.
**Plugin**: an external program that provides an action.
**Docset**: a directory of documentation, the only documentation a participant is given in a run.
**Run**: one participant doing one task with one docset.

## 4. Layout

A product is a directory, `products/<product-id>/`, where `<product-id>` is an identifier. It
contains:

| Path | Requirement | Contents |
|---|---|---|
| `product.md` | REQUIRED | the product document (section 5) |
| `<task-id>/checks.yaml` | REQUIRED, one per task | the task's checks file (section 6) |
| `<task-id>/fixtures/input/` | OPTIONAL | the task's input fixtures: the files the participant starts with |
| `<task-id>/fixtures/output/<name>/` | RECOMMENDED | the task's output fixtures, one directory each (section 8) |
| `checks/` | OPTIONAL | checks files that task checks files include |
| `plugins/<name>/` | OPTIONAL | plugins (section 7) |
| `docsets/<name>/` | REQUIRED, one per declared docset | the docset's files (section 9) |
| anything else | OPTIONAL | for example, tools; processors MUST ignore it unless referenced |

A task's checks file and fixtures MUST be inside its directory, `<task-id>/`. The paths
above for them are RECOMMENDED; the product document names the actual ones. A checks file MAY
include checks files anywhere in the product directory.

## 5. Product documents

### 5.1 Basis

A product document is CommonMark. Its headings MUST be ATX headings (`#` to `######`); setext
headings (underlined with `=` or `-`) MUST NOT be used. Processors read four kinds of element:
**structural headings** (5.2), **fields** (5.3), **prompt blocks** (5.4) and **output fixture lists**
(5.5). Everything else is **prose** (5.6).

A section is a heading and everything after it up to the next heading of the same or a higher
level (fewer `#`), as in ordinary Markdown.

### 5.2 Structural headings

A heading is structural if its text is one of the forms below. Each MUST appear at exactly the
level shown and directly inside the section shown, where "directly inside" means no other
structural heading intervenes. Prose headings may intervene.

| Heading | Level | Inside | Number |
|---|---|---|---|
| `Product: <name>` | 1 | (top) | exactly one, the document's first heading |
| `Docsets` | 2 | Product | exactly one |
| `Docset: <name>` | 3 | Docsets | one or more |
| `Proctor` | 2 | Product | exactly one |
| `Customer: <name>` | 2 | Product | one or more |
| `Use case: <name>` | 3 | Customer | one or more per customer |
| `Task: <task-id>` | 4 | Use case | one or more per use case |
| `Output fixtures` | 5 | Task | at most one per task |
| `Proctor` | 5 | Task | at most one per task |

The labels (`Product:`, `Docset:`, `Customer:`, `Use case:`, `Task:`) and the bare titles
(`Docsets`, `Proctor`, `Output fixtures`) are case-sensitive and reserved: a heading using one in any
other position MUST be rejected.

- A docset's `<name>` MUST be an identifier, unique within the product. Naming a docset for the
  date its contents were fetched (`YYYY-MM-DD`, with a suffix for variants) is RECOMMENDED.
- A task's `<task-id>` MUST be an identifier, unique within the product.
- A customer's or use case's `<name>` MAY end with an explicit identifier, `{#<identifier>}`.
  Without one, the identifier is the name lowercased, with each run of characters other than
  `a-z` and `0-9` replaced by `-`, and leading and trailing `-` removed.

The prose directly under a `Docset:` heading describes the docset: what it is, and how it was
made. It SHOULD be specific enough that someone else could make the same docset.

### 5.3 Fields

A field is a list item whose text begins with a name in bold followed by a colon, inside the bold:

```markdown
- **Outcome:** The partner's policy can refer to the one group we agreed to, and nothing else.
```

The value is the rest of the item, including any continuation lines indented under it. Field
names are case-insensitive.

The set of fields is closed. Each field MUST appear only in the section shown below, in that
section's own text before any subheading. A list item in the form of a field anywhere else, or
with a name not listed for its section, MUST be rejected. This reserves the form: in prose, write
`**Name**:` (colon outside the bold) instead.

| Section | Field | Requirement | Value |
|---|---|---|---|
| Product | `Format` | REQUIRED | `ttc-study/1` |
| Use case | `Outcome` | REQUIRED | prose: the outcome |
| Task | `Checks` | REQUIRED | the path to the task's checks file, as a Markdown link (`[text](path)`) or a code span |
| Task | `Input` | OPTIONAL | a path (link or code span) to the task's input fixtures: a directory of files the participant starts with |
| Task | `Role` | OPTIONAL | a short label, such as `new feature` or `control`, by which results are grouped |

A task has no field for its answer. What the participant should produce, and where, is part of the
task's prompt, as it would be for a real user; what counts as done is in its checks file.

### 5.4 Prompt blocks

A prompt block is a fenced code block whose info string's first word is `prompt`. Its content is
the lines between the fences, with a newline after each. A processor MUST give prompt content to
its recipient exactly, without alteration. To include a fence in a prompt, open the prompt block
with a longer fence.

| Where | Requirement | Meaning |
|---|---|---|
| directly in `Proctor` (level 2) | exactly one | the proctor's system prompt for every task |
| directly in a `Task` | exactly one | the task as the participant receives it, as `task.md` |
| directly in a task's `Proctor` (level 5) | exactly one | the proctor's system prompt for this task, replacing the product's |

"Directly in" means before any subheading of that section. A prompt block anywhere else MUST be
rejected. Code blocks with any other info string, or none, are prose.

A task's prompt SHOULD NOT reveal anything about the study: not the task's identifier, its role,
the docset, or that a study is taking place. The participant must meet exactly what a real user would.

### 5.5 Output fixture lists

Every list item directly in an `Output fixtures` section MUST have this form:

```markdown
- competent `<path>/`: <why>
- wrong `<path>/`: <why>
- no-answer `<path>/`: <why>
```

The first word is the outcome the task's checks must reach for that ending state (section 8). The
path is a directory. The `<why>` is prose, and SHOULD say what makes the ending state right or
wrong. The input fixtures MAY be listed too, as an ending state in which nothing changed.

### 5.6 Prose

Any other heading, paragraph, list item, table, block quote, link or code block is prose. Prose
has no effect on a run, and processors MUST NOT interpret it. Prose is where a study makes its
argument: why each task exists, what its answer key is and what a participant needs to know to reach it.

The product document is never shown to the participant or the proctor, so it MAY contain answer keys.

## 6. Checks files

### 6.1 Basis

A checks file is a YAML 1.2 file containing one mapping:

| Key | Requirement | Value |
|---|---|---|
| `format` | REQUIRED | `ttc-study/1` |
| `description` | OPTIONAL | prose |
| `checks` | REQUIRED | a non-empty list of checks (6.2) and includes (6.3) |

A processor MUST reject a checks file with any other key, and any check with a key not listed in
6.2.

Expressions often contain `: `, ` #`, quotes or a leading `!`, which YAML treats specially (` #`
begins a comment). Quoting expressions with single quotes, or writing them as block scalars
(`>-`), is RECOMMENDED.

### 6.2 Checks

A check is a mapping with at most one **action** key, and these others:

| Key | Requirement | Value |
|---|---|---|
| `id` | REQUIRED with an action, OPTIONAL without | a name matching `^[a-z_][a-z0-9_]*$`, unique in the task: the action's result is bound to it |
| `description` | OPTIONAL | prose |
| `expect` | REQUIRED without an action, OPTIONAL with one | a list of expectations, each a mapping of `that` (an expression) and `else` (a message) |
| `parse` | OPTIONAL, with `read`, `message` or `exec` only | `json`, `hujson`, `yaml` or `text` (the default) |
| `required` | OPTIONAL, with `read`, `message` or `diff` only | boolean, default false (6.5) |
| `stdin` | OPTIONAL, with `exec` only | an expression; its value is the command's input |
| `with` | OPTIONAL, with `uses` only | a mapping of options for the plugin |

The actions:

| Action | Value | Result |
|---|---|---|
| `read` | a path relative to the working directory, which MUST NOT leave it | the file's content, parsed as `parse` says |
| `message` | `final` | the participant's final message, parsed as `parse` says |
| `diff` | `input` | a list of the files that differ between the task's input fixtures and the ending state, each `{path, change}`, `change` being `added`, `modified` or `deleted`, sorted by path |
| `value` | any YAML value | that value: data the participant never sees, such as hidden tests |
| `let` | an expression | its value |
| `http` | a mapping (6.7) | `{status, body, text}` |
| `exec` | a list of strings: a command and its arguments (6.8) | `{exit, stdout, stderr}`, `stdout` parsed as `parse` says |
| `uses` | a plugin's name (section 7) | the value the plugin returns |

`diff` ignores the runner's files (10.1: `task.md`, `docs/`, `question.txt`, `stuck.txt`) and any
top-level name beginning with `.`. `hujson` is JSON extended with `//` and `/* */` comments and
trailing commas.

A check that does nothing, with neither an action nor expectations, MUST be rejected.

### 6.3 Includes

An entry of the form `- include: <path>`, with no other key, is replaced by the checks of the file
at `<path>` (relative to the including file's directory), in order. An included file is a checks
file in its own right (it declares `format`), and MAY include others. A cycle, or a path outside
the product directory, MUST be rejected. Ids MUST be unique across the task's checks after includes
are resolved.

An included file can use the names bound before its include. Such a file SHOULD say in its
`description` which names it expects and which it binds.

### 6.4 Expressions

Expressions are written in the [expr language](https://expr-lang.org/docs/language-definition),
version 1.18, with one added function: `set(map, key, value)`, a copy of `map` with `key` set to
`value`. The variables an expression can use are the ids of the checks before it, and of its own
check if that has an action, each bound to its action's result. A check without an action binds
nothing.

A processor SHOULD reject a checks file containing an expression that doesn't compile.

An `else` message MAY contain placeholders, `{{ <expression> }}`, which are replaced by the
expression's value, written as JSON (so a string appears in quotes).

### 6.5 Evaluation

To evaluate a task's checks against an ending state, a processor MUST do the following:

1. If the working directory contains `stuck.txt`, the outcome is `no-answer` (the participant gave
   up), with the file's content as the reason. Stop.
2. Otherwise, for each check in order:
   1. Perform its action and bind the result to its id. If the action finds nothing (a `read`
      file that doesn't exist, an empty `message`, a `diff` with no changes), the outcome is
      `no-answer` if the check is `required`, and `wrong` otherwise. If a `read`, `message` or
      `exec` result doesn't parse, or a `let`, `stdin` or `http` request expression fails, the
      outcome is `wrong`. Stop.
   2. Evaluate each expectation's `that` in order. Unless the result is the boolean `true`, the
      outcome is `wrong`, with that expectation's `else` message. Stop.
3. If every check is met, the outcome is `competent`.

If evaluating an expression fails with an error (because the ending state has an unexpected shape,
say), the outcome is `wrong`, and the message SHOULD include the error. An error in the study
itself, as distinct from the participant's work (an unreachable endpoint, a crashing plugin), MUST
be reported as an error, not as an outcome.

`required` marks what counts as an attempt. A task in which the participant edits a file
SHOULD begin with a required `diff`, so that a participant who changes nothing has made no
attempt rather than a wrong one.

### 6.6 Preflight

Before any run, a processor MUST verify that everything a task's checks need from the environment
is present (6.7), and MUST NOT start a run if it isn't. A run whose checks can't be evaluated is
wasted.

### 6.7 HTTP

`http` sends a request and binds the response:

- `method`: OPTIONAL; the default is `POST` if there is a body, `GET` if not.
- `url`: REQUIRED.
- `headers`: OPTIONAL, a mapping of header name to value.
- `json`: OPTIONAL, an expression whose value is sent as the JSON body.
- `text`: OPTIONAL, an expression whose value is sent as a plain-text body. At most one of `json`
  and `text` is allowed.

In `url` and header values, `${NAME}` is replaced by the environment variable `NAME`. Secrets MUST
be supplied this way, never written in the file. The result's `body` is the response parsed as
JSON, or null; `text` is the response as a string.

A processor SHOULD retry a request that fails without a response, and MUST NOT retry one that got
a response.

### 6.8 Exec

`exec` runs a command in the ending state's working directory. If the command's name contains a `/`
and isn't absolute, it is relative to the checks file's directory; otherwise it is found on the
`PATH`. The environment adds `TTC_WORKDIR` (the working directory), `TTC_START` (the task's
input fixtures) and `TTC_MESSAGE` (the final message). The exit status is part of the result, not a
verdict: an expectation decides what it means. A command that can't be started is an error in the
study.

`exec` makes a study depend on whatever the command needs. Built-in actions are RECOMMENDED where
they suffice, and a plugin where they don't and the logic is reused.

## 7. Plugins

A plugin provides an action that the built-ins don't. It is a directory, `plugins/<name>/`, in the
product directory, where `<name>` is an identifier, holding `plugin.yaml`:

| Key | Requirement | Value |
|---|---|---|
| `format` | REQUIRED | `ttc-plugin/1` |
| `name` | REQUIRED | the directory's name |
| `description` | OPTIONAL | prose |
| `hooks` | REQUIRED | the hooks it implements; in this version, `check` |
| `command` | REQUIRED | a list of strings: the program and its arguments. A name containing a `/` that isn't absolute is relative to the plugin's directory |
| `options` | OPTIONAL | the option names it accepts in `with` |

A check uses a plugin with `uses: <name>`. A processor MUST reject a `with` key the plugin doesn't
list in `options`, and a `uses` naming no plugin.

To perform the action, a processor runs the command from the plugin's directory and writes one
JSON object to its standard input:

| Member | Value |
|---|---|
| `protocol` | `ttc-plugin/1` |
| `hook` | `check` |
| `options` | the check's `with` mapping |
| `values` | every name bound so far, and its value |
| `workdir` | the ending state's working directory |
| `start` | the task's input fixtures directory, or empty |
| `message` | the participant's final message |

The plugin writes one JSON object to its standard output: `{"value": <any>}`, whose value becomes
the check's result, or `{"error": "<message>"}`, an error in the study. A non-zero exit status is
also an error in the study. A plugin reports what it found; expectations in the checks file decide
whether that's right, so a reader of the checks file can see what's required.

Later versions will add hooks, for example to set up and tear down an environment the participant
works in. A processor MUST reject a plugin whose `hooks` don't include the one it's used for.

## 8. Fixtures

A fixture is a fixed asset a test uses.

**Input fixtures** set up the starting state: the directory named by a task's `Input` field, whose
contents are copied into the participant's working directory (10.1).

**Output fixtures** are ending states with the outcome the task's checks must reach for them. Each
is a directory that stands in for the participant's working directory at the end of a run. A file
named `.message` in it, if present, is the participant's final message, and is not part of the
ending state. An output fixture is evaluated exactly as a run's ending state is (6.5), against the
task's input fixtures.

A task SHOULD have, at least:

- its input fixtures, unchanged, which SHOULD be `no-answer` (doing nothing isn't an attempt) and
  MUST NOT be `competent`;
- an answer key, which MUST be `competent`;
- one or more near misses, plausible wrong answers, which MUST be `wrong`.

A processor that tests fixtures MUST evaluate each output fixture and report any whose outcome
differs from the one declared. A task with no output fixtures SHOULD be reported, since nothing
shows its checks work.

## 9. Docsets

A docset is the directory `docsets/<name>/`. Its files, at any depth, are the documentation; files
and directories whose names begin with `.` are not part of the docset, and MAY hold notes about it
(such as where and when it was fetched). An empty docset is valid: it gives the participant no
documentation, which measures what the participant already knows.

How a docset is made is outside this format. Its `Docset:` section says how (5.2).

## 10. Runs

This section specifies what a conforming runner does with a study. It exists so that results from
different runners mean the same thing.

Sections 10.1 to 10.3 describe a runner for agent participants. A study of people follows the same
protocol by other means: the participant gets the same `task.md`, input fixtures and docset, asks the
proctor when stuck, says when they're done or giving up, and is measured as 10.4 describes.

### 10.1 The participant's working directory

For each run, a runner MUST create a new working directory, outside the product directory and any
directory containing it, holding exactly:

- `task.md`: the task's prompt (5.4);
- the contents of the task's `Input` directory, if it has one, at the top level;
- `docs/`: a copy of the docset, without its dotfiles (9).

The participant MUST be able to read, search and write files in its working directory, and MUST NOT be
able to read anything outside it, run commands, or reach the network. The runner's own instructions
to the participant (its system prompt) are part of the runner; they MUST NOT conflict with this
protocol, and every result MUST record their SHA-256 (10.5).

### 10.2 Help

When the participant can't find something in the docs, it writes its question to `question.txt` and
ends its turn. The runner removes the file, asks the proctor, and resumes the participant with the
answer. Each question is one ILF, whether or not it's answered. A runner MAY limit the number of
questions it answers in a run; it MUST record the limit, and MUST count questions past it.

The proctor receives the proctor prompt (5.4) as its system prompt and the question as its message.
It MAY use its own knowledge and the web. It MUST NOT have access to the product directory or the
participant's working directory, so it can't see answer keys, checks or fixtures.

### 10.3 Ending a run

The run ends when the participant ends its turn without a pending question. Either it has done the
task, and says so in its final message, or it can't, and has written why to `stuck.txt`. The
runner's instructions MUST tell the participant both ways to end. The ending state is then evaluated
(6.5), and its outcome is the run's:

- `competent`: every check is met;
- `wrong`: a check isn't;
- `no-answer`: the participant gave up, or a required check found nothing.

### 10.4 Measures

**TTC** is wall-clock time from the participant receiving the task to the end of the run, including
time spent waiting for help, as in a study of people. Participants work at different speeds, and so
do machines: TTC is compared between docsets with the participant held fixed, and a runner MUST
record anything it controls that affects it (such as how many runs execute at once). The time spent
waiting for the proctor's answers MUST also be recorded separately (`help_seconds`).

**ILF** is the number of questions the participant asked (10.2).

**Effort** is the participant's work, counted rather than timed, so it doesn't depend on speed:

- **Steps**: the participant's actions, such as reading a page, searching, or writing a file. For
  an agent, its tool calls. REQUIRED.
- **Tokens**: for an agent, every input token its model processed (cached or not) plus every
  output token, across the run. REQUIRED for agents whose backend reports them.
- **Docs read**: how much documentation the participant took in (10.5). RECOMMENDED.

The proctor's own steps and tokens are not part of the participant's effort. ILF measures the help;
counting the proctor's work as well would count the help twice. (TTC does include the time the
participant spends waiting for an answer, as it always has with people; `help_seconds` lets a
reader of the results take it out.)

### 10.5 Results

A runner MUST write one JSON object per run, with at least these members:

| Member | Value |
|---|---|
| `run_id` | unique per run |
| `product`, `customer`, `use_case`, `task`, `role`, `docset` | identifiers (and role label) from the study |
| `outcome` | `competent`, `wrong` or `no-answer` |
| `competent` | boolean |
| `check_message` | the outcome's message |
| `checks` | each check evaluated, in order: its id (or position), whether it was met, and its message if not |
| `changes` | the files that differ from the input fixtures (as `diff` reports them), with the content of each added or modified file |
| `final_participant_message` | the participant's final message |
| `ttc_seconds` | TTC (10.4) |
| `help_seconds` | the part of TTC spent waiting for the proctor |
| `concurrent_runs` | how many runs were executing at once |
| `ilf` | the number of questions |
| `effort` | an object: `steps`, `tokens`, `input_tokens`, `output_tokens`, `turns`, `docs_chars_read` |
| `qa` | the questions and answers, in order |
| `participant_model`, `proctor_model` | the models requested |
| `participant_models_reported` | the models the backend reported using |
| `inputs` | SHA-256 of the docset, the task (prompt and input fixtures), the participant instructions, and the proctor prompt |
| `transcript` | every tool call the participant made, and each question and answer |

`docs_chars_read` counts the characters returned to the participant by reads and searches of `docs/`.
A runner MAY add members.

## 11. Conformance and versioning

A study conforms to `ttc-study/1` if its product document declares `- **Format:** ttc-study/1`,
every checks file declares `format: ttc-study/1`, every plugin declares `format: ttc-plugin/1`, and
every file satisfies the requirements here.

A processor conforms if it accepts every conforming study, rejects studies as this document
requires, and, if it runs studies, follows section 10.

A future version that changes the meaning of a conforming study will have a new identifier. A
processor MUST reject a study whose format it doesn't implement.

## Appendix A. A minimal study

`products/widgets/product.md`:

````markdown
# Product: Widgets

- **Format:** ttc-study/1

## Docsets

### Docset: 2027-01-05

The Widgets docs site, mirrored on 5 January 2027.

## Proctor

```prompt
You're an expert on Widgets. Answer the colleague's question directly.
```

## Customer: A widget builder {#builder}

### Use case: Configure a widget {#configure}

- **Outcome:** The widget's configuration file sets the size the user asked for.

#### Task: set-size

- **Checks:** [set-size/checks.yaml](set-size/checks.yaml)
- **Input:** [set-size/fixtures/input/](set-size/fixtures/input/)

```prompt
Make the widget size 3. Its configuration is `widget.json`.
```

##### Output fixtures

- no-answer `set-size/fixtures/input/`: the starting configuration, unchanged
- competent `set-size/fixtures/output/solution/`: size 3
- wrong `set-size/fixtures/output/nearmiss-string/`: size "3", a string
````

`products/widgets/set-size/checks.yaml`:

```yaml
format: ttc-study/1
checks:
  - id: changes
    diff: input
    required: true
  - id: widget
    read: widget.json
    parse: json
    expect:
      - that: 'widget.size == 3'
        else: 'the size is {{ widget.size }}, not 3'
```

Each fixture directory holds a `widget.json`: `{"size": 1}` in the input,
`{"size": 3}` in `solution`, `{"size": "3"}` in `nearmiss-string`.
