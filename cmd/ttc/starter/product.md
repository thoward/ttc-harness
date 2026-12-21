# Product: Widgets

- **Format:** ttc-study/1

Widgets are configured with a `widget.json` file. This study tests whether the Widgets docs teach a
new user to change a widget's size.

## Docsets

### Docset: {{DATE}}

The Widgets configuration reference, as published on {{DATE}}.

### Docset: none

No docs, to measure what the participant knows already.

## Proctor

```prompt
You are an expert on Widgets, answering a colleague's question. Answer directly and briefly.
```

## Customer: A widget builder {#builder}

### Use case: Resize a widget {#resize}

- **Outcome:** The widget's configuration makes it the size the user asked for.

#### Task: set-size

- **Fixtures:** [set-size/fixtures/](set-size/fixtures/)
- **Checks:** [set-size/checks.yaml](set-size/checks.yaml)

The size lives in `geometry.span`, which the docs explain; nothing else should change.

```prompt
Make our widget size 3. Its configuration is `widget.json`.
```
