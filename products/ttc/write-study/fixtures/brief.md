# Brief: a ttc study for Brewlog

We want to find out whether Brewlog's configuration reference teaches a new user to change a recipe.

- **Product:** Brewlog, id `brewlog`. It logs coffee brews, and is configured with `brewlog.json`.
- **Customer:** a home barista (id `barista`).
- **Use case:** dial in a recipe (id `dial-in`). Outcome: Brewlog's default recipe uses the ratio the user asked
  for, and nothing else in it changed.
- **Task:** `set-ratio`. Its fixtures and checks are already in `products/brewlog/set-ratio/`. The participant
  gets exactly this prompt:

  > Change our default brew ratio to 1:16 (16 grams of water per gram of coffee). Brewlog's configuration is `brewlog.json`.

- **Docsets:** `2027-01-05`, the configuration reference as published on 5 January 2027 (already in
  `products/brewlog/docsets/`), and `none`, no docs.
- **Proctor:** the expert answers with exactly this prompt:

  > You are an expert on Brewlog, answering a colleague's question. Answer directly and briefly.
