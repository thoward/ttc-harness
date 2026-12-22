# Writing checks

A task's checks decide whether a run succeeded. They look at the **ending state**, what the
participant left behind, and compare it with what it should be.

Checks live in one YAML file per task, `<task-id>/checks.yaml`, which the task links to:

```markdown
- **Checks:** [set-size/checks.yaml](set-size/checks.yaml)
```

## How checks work

A checks file is a list. `ttc` runs the checks in order, and stops at the first one that fails.

```yaml
format: ttc-study/1
checks:
  - id: widget            # the name for this check's result
    read: widget.json     # what it does: read the participant's widget.json
    parse: json           # ...as JSON
    expect:               # what must be true
      - that: 'widget.geometry?.span == 3'
        else: 'the span is {{ widget.geometry?.span }}, not 3'
```

A check can do two things, and most do both:

- **An action**, such as reading a file or calling an API. Its result gets the check's `id` as its
  name, so expectations and later checks can use it.
- **Expectations**: a list of conditions. Each `that` must be true, and if one isn't, the run is
  `wrong`, with that expectation's `else` as the message.

A check can also have only an action, to set up a name for later checks, or only expectations, to
test names that earlier checks set up.

The run's outcome:

- **competent**: every check passed.
- **wrong**: a check failed.
- **no-answer**: the participant gave up, or a `required` check found nothing (below).

## Actions

Each check has at most one action.

### `read`: a file the participant left

```yaml
- id: config
  read: config/app.yaml    # relative to the participant's working directory
  parse: yaml              # json, hujson, yaml, or text (the default)
```

If the file doesn't exist, the run is `wrong` ("config/app.yaml doesn't exist"), or `no-answer` if
the check is `required`. If it doesn't parse, the run is `wrong`. `hujson` is JSON that allows
comments and trailing commas.

### `diff`: what changed

```yaml
- id: changes
  diff: start
  required: true
```

The result is a list of the files that differ from the starting state, each with its `path` and
its `change` (`added`, `modified` or `deleted`). With `required: true`, a participant who changed
nothing has made no attempt, which is different from making a wrong one. Most tasks that ask for a
change should start with this check.

Without `required`, no changes is just an empty list. For a task whose answer is what the
participant says, that checks it left everything alone:

```yaml
- id: changes
  diff: start
  expect:
    - that: 'len(changes) == 0'
      else: 'changed {{ map(changes, .path) }}; the task was only to answer'
```

To require that only certain files change:

```yaml
  expect:
    - that: 'all(changes, {.path == "widget.json"})'
      else: 'changed {{ map(changes, .path) }}; only widget.json should change'
```

### `message`: what the participant said

```yaml
- id: reply
  message: final
  expect:
    - that: 'reply contains "8443"'
      else: the answer doesn't give the port
```

The participant's final message, for tasks whose answer is something it tells you. `parse` works
here too, if the task asks for a structured reply.

### `value`: data you supply

```yaml
- id: hidden_tests
  value:
    - {src: "group:ci", accept: ["tag:staging:443"]}
    - {src: "group:ops", deny: ["tag:staging:443"]}
```

Any YAML value. Use it for data the participant never sees, such as tests to run against its work.

### `let`: compute something

```yaml
- id: grants
  let: config.grants ?? []
- id: submitted
  let: 'set(policy, "tests", concat(policy.tests ?? [], hidden_tests))'
```

The result is the value of an expression (see [Expressions](#expressions)).

### `http`: call an API

```yaml
- id: validator
  http:
    method: POST
    url: https://api.example.com/v1/validate
    headers:
      Authorization: Bearer ${EXAMPLE_API_KEY}
    json: submitted              # an expression; its value is sent as the JSON body
  expect:
    - that: 'validator.status == 200 && validator.body.valid == true'
      else: 'the validator said {{ validator.body }}'
```

The result has `status`, `body` (the response parsed as JSON, or `nil`) and `text` (the response
as a string). To send plain text instead of JSON, use `text:` with an expression. With no body, the
method defaults to `GET`; with one, `POST`.

Write secrets as `${NAME}`, which is replaced by the environment variable `NAME`, and never put
them in the file. `ttc` checks that every variable is set before it starts any runs.

### `exec`: run a command

```yaml
- id: lint
  exec: [./lint.sh, --strict]
  parse: json
  expect:
    - that: 'lint.exit == 0'
      else: 'the linter failed: {{ lint.stderr }}'
```

The command runs in the participant's working directory. A command name with a `/` in it (like
`./lint.sh`) is relative to the checks file's directory; otherwise it's looked up on your `PATH`.
Arguments are passed as they are, so a path in them is relative to the working directory: to run
a script that's next to the checks, make it the command (`[./lint.py]`), not an argument
(`[python3, ./lint.py]`).
The result has `exit` (the exit code), `stdout` (parsed as `parse` says) and `stderr`. To send the
command input, add `stdin:` with an expression. It also gets these environment variables:
`TTC_WORKDIR` (the working directory), `TTC_START` (the task's fixtures) and `TTC_MESSAGE` (the
final message).

A study that uses `exec` depends on whatever the command needs. Prefer the built-in actions where
they're enough.

### `uses`: a plugin

See [Plugins](#plugins).

## Expressions

`that`, `let`, `json`, `text` and `stdin` are written in [expr](https://expr-lang.org/docs/language-definition),
a small expression language. The names available are the ids of the checks before this one, and
this check's own id.

What you'll use most:

| Write | Means |
|---|---|
| `widget.geometry.span` | a field |
| `widget.geometry?.span` | a field, or `nil` if `geometry` is missing |
| `policy.grants ?? []` | `grants`, or an empty list if it's missing |
| `len(x)` | length of a list, map or string |
| `"acls" in policy` | the map has the key |
| `any(list, {#.port == 443})` | some item matches (`#` is the item) |
| `all(list, {...})`, `none(list, {...})` | every item, or no item, matches |
| `filter(list, {...})`, `map(list, {...})` | matching items; transformed items |
| `keys(map)`, `sort(list)` | a map's keys; a sorted list |
| `concat(a, b)` | two lists joined |
| `set(map, "key", value)` | a copy of the map with one key set (added by `ttc`) |
| `x contains "y"`, `trim(s)` | string tests and helpers |

If an expression fails on the participant's work, the run is `wrong`, and the message says why. A
nested field on a missing value fails like this, so use `?.` and `??` when the participant might
leave something out.

`else` messages can include values: `{{ expression }}` is replaced with the value, written as JSON,
so a string `"3"` and a number `3` look different.

## YAML pitfalls

Expressions often contain characters that YAML treats specially. The worst is ` #` (a space, then
`#`), which YAML reads as the start of a comment, silently cutting off your expression. `: `, quotes
and a leading `!` cause trouble too. **Quote every expression in single quotes**, or write it as a
block:

```yaml
- that: 'any(changes, {#.path == "widget.json"})'
  else: widget.json wasn't changed
- that: >-
    grant.src == ["group:sre"]
    && grant.ip == ["tcp:443"]
  else: the grant is wrong
```

`ttc` compiles every expression when it loads a study, so most mistakes show up in `ttc show`, before
any run.

## Sharing checks: `include`

Checks that several tasks need can live in a shared file, usually in the product's `checks/`
directory:

```yaml
format: ttc-study/1
checks:
  - include: ../checks/policy-edited.yaml    # its checks run here, in order
  - id: grants
    let: policy.grants ?? []
  # ...
  - include: ../checks/validate.yaml
```

An included file is a checks file of its own. It can use names set up before it, so say in its
`description` which names it needs and which it provides. Ids must be unique across everything a
task's checks include.

## Giving up

The participant is told that if it can't do the task, it should write the reason to `stuck.txt`. If
that file exists when the run ends, the outcome is `no-answer`, with the reason as the message, and
no checks run.

## Trying checks by hand

`ttc check` runs a task's checks against any directory, as if a participant had left it behind:

```sh
ttc check --product widgets --task set-size path/to/a/directory
ttc check --product widgets --task set-size --message reply.txt path/to/a/directory
```

```
  ok    changes
  FAIL  widget: the span is "3", not 3
wrong: the span is "3", not 3
```

It's the quickest way to make sure your checks pass a right answer and catch the mistakes you care
about. It exits with 0 if the outcome is `competent`, and 1 otherwise.

## Plugins

When the built-in actions aren't enough, and you'll need the same logic in more than one place, write
a plugin: any program that reads one JSON request and prints one JSON result. It can be written in
any language.

A plugin is a directory, `plugins/<name>/`, in the product, with a `plugin.yaml`:

```yaml
format: ttc-plugin/1
name: line-count
description: Counts the lines in a file the participant wrote.
hooks: [check]
command: [./line-count.py]     # relative to the plugin's directory
options: [file]                # the options a check may pass it
```

and the program, here `plugins/line-count/line-count.py`:

```python
#!/usr/bin/env python3
import json, pathlib, sys

request = json.load(sys.stdin)
path = pathlib.Path(request["workdir"]) / request["options"]["file"]
lines = len(path.read_text().splitlines()) if path.exists() else None
print(json.dumps({"value": lines}))
```

A check uses it like a built-in action:

```yaml
- id: lines
  uses: line-count
  with: {file: widget.json}
  expect:
    - that: 'lines != nil && lines <= 10'
      else: 'widget.json has {{ lines }} lines; keep it short'
```

The request it gets on standard input:

| Field | Value |
|---|---|
| `protocol` | `ttc-plugin/1` |
| `hook` | `check` |
| `options` | the check's `with` |
| `values` | every name set up by earlier checks |
| `workdir` | the participant's working directory |
| `start` | the task's fixtures directory |
| `message` | the participant's final message |

It answers on standard output with `{"value": ...}`, which becomes the check's result, or
`{"error": "..."}` if it couldn't do its job. An error, or a non-zero exit, stops the run as an
error in the study rather than a verdict on the participant. A plugin reports what it found, and
the checks file's expectations decide whether that's right, so anyone reading the checks can see
what's required.

`ttc` rejects a `with` option that the plugin doesn't list, and a `uses` naming a plugin that doesn't
exist.

## Reference

The [TTC Study Format](../SPEC.md), section 6, defines checks files exactly, and section 7 defines
plugins.
