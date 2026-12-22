# Product: Brewlog

- **Format:** ttc-study/1

Brewlog logs coffee brews, and is configured with `brewlog.json`. This study tests whether its
docs teach a new user to configure it.

## Docsets

### Docset: 2027-01-05

Brewlog's docs (configuration, the checker and the API), as published on 5 January 2027.

### Docset: none

No docs, to measure what the participant knows already.

## Proctor

```prompt
You are an expert on Brewlog, answering a colleague's question. Answer directly and briefly.
```

## Customer: A home barista {#barista}

### Use case: Dial in a recipe {#dial-in}

- **Outcome:** Brewlog's default recipe uses what the user asked for, and nothing else in the configuration changed.

#### Task: set-ratio

- **Fixtures:** [set-ratio/fixtures/](set-ratio/fixtures/)
- **Checks:** [set-ratio/checks.yaml](set-ratio/checks.yaml)

```prompt
Change our default brew ratio to 1:16 (16 grams of water per gram of coffee). Brewlog's configuration is `brewlog.json`.
```

#### Task: set-temp

- **Fixtures:** [set-temp/fixtures/](set-temp/fixtures/)
- **Checks:** [set-temp/checks.yaml](set-temp/checks.yaml)

```prompt
Raise our default water temperature to 96°C. Brewlog's configuration is `brewlog.json`.
```

### Use case: Understand the setup {#setup}

- **Outcome:** The user learns what their configuration says, and it's left as it was.

#### Task: default-grind

- **Fixtures:** [default-grind/fixtures/](default-grind/fixtures/)
- **Checks:** [default-grind/checks.yaml](default-grind/checks.yaml)

```prompt
What grind does our default recipe use? Just tell me; don't change anything. Brewlog's configuration is `brewlog.json`.
```

### Use case: Save a new recipe {#recipes}

- **Outcome:** Brewlog has the recipe the user described, and accepts the configuration.

#### Task: add-recipe

- **Fixtures:** [add-recipe/fixtures/](add-recipe/fixtures/)
- **Checks:** [add-recipe/checks.yaml](add-recipe/checks.yaml)

```prompt
Add a recipe named `cold-brew` for our French press: the coarsest grind Brewlog supports, 1:8, and 20°C water. Brewlog's configuration is `brewlog.json`.
```
