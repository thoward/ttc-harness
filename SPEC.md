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
- **check files** (YAML): how each task's answer is graded;
- **fixtures** and **docsets**: plain files and directories that those two refer to.

The format sits between two failure modes. Free-form Markdown is pleasant to write but forces a
processor to guess, and guesses break. A fully structured format is easy to process but hides the
argument a study makes. So the product document is Markdown with a small, fixed set of structural
elements, and everything else in it is prose; the checks, which are configuration rather than
argument, are YAML.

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
**Task**: a concrete exercise, given to a participant, whose answer shows whether the outcome happened.
**Participant**: the person or agent doing the task.
**Proctor**: the expert the participant may ask for help. Each question is one ILF.
**Check**: an automated test of a task's answer.
**Fixture**: a file with a known correct verdict, used to test a check.
**Docset**: a directory of documentation, the only documentation a participant is given in a run.
**Run**: one participant doing one task with one docset.

## 4. Layout

A product is a directory, `products/<product-id>/`, where `<product-id>` is an identifier. It
contains:

| Path | Requirement | Contents |
|---|---|---|
| `product.md` | REQUIRED | the product document (section 5) |
| `<task-id>/` | REQUIRED, one per task | that task's check files, and its fixtures |
| `<task-id>/fixtures/` | RECOMMENDED | the task's fixtures, and its workspace if it has one |
| `docsets/<name>/` | REQUIRED, one per declared docset | the docset's files (section 8) |
| anything else | OPTIONAL | for example, shared check files or tools; processors MUST ignore it unless referenced |

A task's own check files, workspace and fixtures MUST be inside its directory, `<task-id>/`. A
check file MAY extend a shared check file anywhere in the product directory; `checks/` is
RECOMMENDED for those.

## 5. Product documents

### 5.1 Basis

A product document is CommonMark. Its headings MUST be ATX headings (`#` to `######`); setext
headings (underlined with `=` or `-`) MUST NOT be used. Processors read four kinds of element:
**structural headings** (5.2), **fields** (5.3), **prompt blocks** (5.4) and **fixture lists**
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
| `Fixtures` | 5 | Task | at most one per task |
| `Proctor` | 5 | Task | at most one per task |

The labels (`Product:`, `Docset:`, `Customer:`, `Use case:`, `Task:`) and the bare titles
(`Docsets`, `Proctor`, `Fixtures`) are case-sensitive and reserved: a heading using one in any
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
| Task | `Answer` | REQUIRED | a file name: where the participant writes its answer, relative to its working directory |
| Task | `Check` | REQUIRED, repeatable | one or more paths to check files, each a Markdown link (`[text](path)`) or a code span |
| Task | `Workspace` | OPTIONAL | a path (link or code span) to a directory of files the participant starts with |
| Task | `Role` | OPTIONAL | a short label, such as `new feature` or `control`, by which results are grouped |

A task's checks run in the order they're listed (6.4).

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

### 5.5 Fixture lists

Every list item directly in a `Fixtures` section MUST have this form:

```markdown
- pass `<path>`: <why>
- fail `<path>`: <why>
```

`pass` or `fail` is the verdict the task's checks must reach for that file (section 7). The
`<why>` is prose, and SHOULD say what makes the file right or wrong.

### 5.6 Prose

Any other heading, paragraph, list item, table, block quote, link or code block is prose. Prose
has no effect on a run, and processors MUST NOT interpret it. Prose is where a study makes its
argument: why each task exists, what its answer key is and what a participant needs to know to reach it.

The product document is never shown to the participant or the proctor, so it MAY contain answer keys.

## 6. Check files

### 6.1 Basis

A check file is a YAML 1.2 file containing one mapping. It SHOULD have the extension `.yaml` and a
name that says what it checks. Its keys:

| Key | Requirement | Value |
|---|---|---|
| `format` | REQUIRED | `ttc-study/1` |
| `description` | OPTIONAL | prose |
| `extends` | OPTIONAL | a path to another check file, relative to this file's directory |
| `parse` | REQUIRED, unless `exec` is given or an extended file gives it | `json`, `hujson` or `text` |
| `let` | OPTIONAL | a mapping of identifier to expression, in order |
| `rules` | OPTIONAL | a list of mappings, each with `expect` (an expression) and `fail` (a message) |
| `append` | OPTIONAL | a mapping of key to list |
| `http` | OPTIONAL | a mapping: `method`, `url`, `headers`, `pass`, `fail` (6.6) |
| `exec` | OPTIONAL | a list of strings: a command and its arguments (6.7) |
| `pass_message` | OPTIONAL | the message reported when the answer passes |

A processor MUST reject a check file with any other key. A check file MUST have at least one of
`rules`, `http` or `exec` after `extends` is resolved: a check that tests nothing passes anything.
`exec` MUST NOT be combined with `let`, `rules`, `append` or `http`.

Expressions often contain `: `, `#`, quotes or a leading `!`, which YAML treats specially. Quoting
expressions with single quotes, or writing them as block scalars (`>-`), is RECOMMENDED.

### 6.2 Extends

A check file that `extends` another is the other with this one layered on top: the base's `let`
entries, `rules` and `append` lists come first and this file's are added after them; this file's
`parse`, `http`, `exec` and `pass_message` replace the base's where given. A base MAY itself
extend another. A cycle MUST be rejected.

### 6.3 Expressions

Expressions are written in the [expr language](https://expr-lang.org/docs/language-definition),
version 1.18. These variables are defined:

| Variable | Where | Value |
|---|---|---|
| `answer` | everywhere | the parsed answer: for `json` and `hujson`, the JSON value; for `text`, a string |
| each `let` name | after its definition | its expression's value |
| `status` | `http.pass` | the HTTP status code |
| `body` | `http.pass` | the response body parsed as JSON, or nil |
| `text` | `http.pass` | the response body as a string |

A processor SHOULD reject a check file containing an expression that doesn't compile.

A `fail` message MAY contain placeholders, `{{ <expression> }}`, which are replaced by the
expression's value, written as JSON (so a string appears in quotes).

### 6.4 Grading

To grade an answer file against one check, a processor MUST do the following, in order, stopping
at the first failure:

1. **Parse.** Read the file as `parse` says. `hujson` is JSON extended with `//` and `/* */`
   comments and trailing commas. If the file doesn't exist or doesn't parse, the answer fails.
2. **Let.** Evaluate each `let` expression in order, binding its name.
3. **Rules.** Evaluate each rule's `expect`. Unless the result is the boolean `true`, the answer
   fails, with that rule's `fail` message.
4. **Append.** For each `append` key, add the list's items to the end of the answer's top-level
   list of that name, creating it if absent. If the answer isn't an object, it fails. Appended data
   is how a check adds tests the participant never sees.
5. **HTTP.** If `http` is given, send it (6.6).

If every step succeeds, the answer passes, with `pass_message`.

If evaluating an expression fails with an error (for example, because the answer has an unexpected
shape), the answer fails, and the message SHOULD include the error. An error in the check itself,
as distinct from the answer (an unreachable validator, say), MUST be reported as an error, not as a
verdict on the answer.

A task with several checks passes only if each passes, run in the order the `Check` field lists
them. The first failure is the verdict.

### 6.5 Preflight

Before any run, a processor MUST verify that everything a task's checks need from the environment
is present (6.6), and MUST NOT start a run if it isn't. A run whose check can't be graded is wasted.

### 6.6 HTTP

`http` sends the answer, as JSON, after the append step, to a live validator:

- `method`: OPTIONAL, default `POST`.
- `url`: REQUIRED.
- `headers`: OPTIONAL, a mapping of header name to value. In a value, `${NAME}` is replaced by the
  environment variable `NAME`. Secrets MUST be supplied this way, never written in the file.
- `pass`: REQUIRED, an expression over `status`, `body` and `text`. The answer passes if it is
  `true`.
- `fail`: OPTIONAL, the message when it isn't; the processor appends the status and response body.

A processor SHOULD retry a request that fails without a response, and MUST NOT retry one that got
a response.

### 6.7 Exec

`exec` runs a command, from the check file's directory, with the answer file's absolute path
appended as its last argument. Exit status 0 means the answer passes and 1 that it fails; anything
else is an error in the check. The first line of the command's output is the message. Exec makes a
study depend on whatever the command needs; built-in checks are RECOMMENDED where they suffice.

## 7. Fixtures

A fixture is a file listed in a task's `Fixtures` section with the verdict the task's checks must
reach for it. A task SHOULD have, at least:

- its workspace's starting file, which MUST fail (doing nothing isn't doing the task);
- an answer key, which MUST pass;
- one or more near misses, plausible wrong answers, which MUST fail.

A processor that tests fixtures MUST grade each one and report any whose verdict differs from the
one declared. A task with no fixtures SHOULD be reported, since nothing shows its check works.

## 8. Docsets

A docset is the directory `docsets/<name>/`. Its files, at any depth, are the documentation; files
and directories whose names begin with `.` are not part of the docset, and MAY hold notes about it
(such as where and when it was fetched). An empty docset is valid: it gives the participant no
documentation, which measures what the participant already knows.

How a docset is made is outside this format. Its `Docset:` section says how (5.2).

## 9. Runs

This section specifies what a conforming runner does with a study. It exists so that results from
different runners mean the same thing.

Sections 9.1 and 9.2 describe a runner for agent participants. A study of people follows the same
protocol by other means: the participant gets the same `task.md`, workspace and docset, asks the
proctor when stuck, and is measured as 9.3 describes.

### 9.1 The participant's working directory

For each run, a runner MUST create a new working directory, outside the product directory and any
directory containing it, holding exactly:

- `task.md`: the task's prompt (5.4);
- the contents of the task's `Workspace` directory, if it has one, at the top level;
- `docs/`: a copy of the docset, without its dotfiles (8).

The participant MUST be able to read, search and write files in its working directory, and MUST NOT be
able to read anything outside it, run commands, or reach the network. The runner's own instructions
to the participant (its system prompt) are part of the runner; they MUST NOT conflict with this
protocol, and every result MUST record their SHA-256 (9.4).

### 9.2 Help

When the participant can't find something in the docs, it writes its question to `question.txt` and
stops. The runner removes the file, asks the proctor, and resumes the participant with the answer. Each
question is one ILF, whether or not it's answered. A runner MAY limit the number of questions it
answers in a run; it MUST record the limit, and MUST count questions past it.

The proctor receives the proctor prompt (5.4) as its system prompt and the question as its message.
It MAY use its own knowledge and the web. It MUST NOT have access to the product directory or the
participant's working directory, so it can't see answer keys, checks or fixtures.

### 9.3 Outcome and measures

The run ends when the participant stops without a pending question. Its **outcome** is:

- `competent`: the answer file exists and the task's checks pass;
- `wrong`: the answer file exists and a check fails;
- `no-answer`: there is no answer file.

**TTC** is wall-clock time from the participant receiving the task to the end of the run, including
time spent waiting for help, as in a study of people. Participants work at different speeds, and so
do machines: TTC is compared between docsets with the participant held fixed, and a runner MUST
record anything it controls that affects it (such as how many runs execute at once). The time spent
waiting for the proctor's answers MUST also be recorded separately (`help_seconds`).

**ILF** is the number of questions the participant asked (9.2).

**Effort** is the participant's work, counted rather than timed, so it doesn't depend on speed:

- **Steps**: the participant's actions, such as reading a page, searching, or writing a file. For
  an agent, its tool calls. REQUIRED.
- **Tokens**: for an agent, every input token its model processed (cached or not) plus every
  output token, across the run. REQUIRED for agents whose backend reports them.
- **Docs read**: how much documentation the participant took in (9.4). RECOMMENDED.

The proctor's own steps and tokens are not part of the participant's effort. ILF measures the help;
counting the proctor's work as well would count the help twice. (TTC does include the time the
participant spends waiting for an answer, as it always has with people; `help_seconds` lets a
reader of the results take it out.)

### 9.4 Results

A runner MUST write one JSON object per run, with at least these members:

| Member | Value |
|---|---|
| `run_id` | unique per run |
| `product`, `customer`, `use_case`, `task`, `role`, `docset` | identifiers (and role label) from the study |
| `outcome` | `competent`, `wrong` or `no-answer` |
| `competent` | boolean |
| `check_message` | the verdict's message |
| `ttc_seconds` | TTC (9.3) |
| `help_seconds` | the part of TTC spent waiting for the proctor |
| `concurrent_runs` | how many runs were executing at once |
| `ilf` | the number of questions |
| `effort` | an object: `steps`, `tokens`, `input_tokens`, `output_tokens`, `turns`, `docs_chars_read` |
| `qa` | the questions and answers, in order |
| `answer` | the answer file's content, or null |
| `participant_model`, `proctor_model` | the models requested |
| `participant_models_reported` | the models the backend reported using |
| `inputs` | SHA-256 of the docset, the task (prompt, answer file name and workspace), the participant instructions, and the proctor prompt |
| `transcript` | every tool call the participant made, and each question and answer |

`docs_chars_read` counts the characters returned to the participant by reads and searches of `docs/`.
A runner MAY add members.

## 10. Conformance and versioning

A study conforms to `ttc-study/1` if its product document declares `- **Format:** ttc-study/1`,
every check file declares `format: ttc-study/1`, and every file satisfies the requirements here.

A processor conforms if it accepts every conforming study, rejects studies as this document
requires, and, if it runs studies, follows section 9.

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

- **Answer:** `answer.json`
- **Check:** [set-size/size.yaml](set-size/size.yaml)

```prompt
Write a widget configuration that makes the widget size 3, to `answer.json`.
```

##### Fixtures

- pass `set-size/fixtures/solution.json`: size 3
- fail `set-size/fixtures/nearmiss-string.json`: size "3", a string
````

`products/widgets/set-size/size.yaml`:

```yaml
format: ttc-study/1
parse: json
rules:
  - expect: 'answer.size == 3'
    fail: 'the size is {{ answer.size }}, not 3'
```
