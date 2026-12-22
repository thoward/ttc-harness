# Product: Brewlog

- **Format:** ttc-study/1

Brewlog logs coffee brews, and is configured with `brewlog.json`. This study tests whether its
configuration reference teaches a new user to change a recipe.

## Docsets

### Docset: 2027-01-05

The Brewlog configuration reference, as published on 5 January 2027.

### Docset: none

No docs, to measure what the participant knows already.

## Proctor

```prompt
You are an expert on Brewlog, answering a colleague's question. Answer directly and briefly.
```

## Customer: A home barista {#barista}

### Use case: Dial in a recipe {#dial-in}

- **Outcome:** Brewlog's default recipe uses the ratio the user asked for, and nothing else in it changed.

#### Task: set-ratio

- **Fixtures:** [set-ratio/fixtures/](set-ratio/fixtures/)
- **Checks:** [set-ratio/checks.yaml](set-ratio/checks.yaml)

```prompt
Change our default brew ratio to 1:16 (16 grams of water per gram of coffee). Brewlog's configuration is `brewlog.json`.
```
