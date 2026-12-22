# Brief: a ttc study for Brewlog

We want to find out whether Brewlog's docs teach a new user to change a recipe.

- **Product:** Brewlog, id `brewlog`. It logs coffee brews, and is configured with `brewlog.json`.
- **Customer:** a home barista (id `barista`).
- **Use case:** dial in a recipe (id `dial-in`). Outcome: Brewlog's default recipe uses what the user
  asked for, and nothing else in the configuration changed.
- **Tasks:** `set-ratio` and `set-temp`. Their fixtures and checks are already in `products/brewlog/`.
  The participant gets exactly these prompts:
  - `set-ratio`: Change our default brew ratio to 1:16 (16 grams of water per gram of coffee). Brewlog's configuration is `brewlog.json`.
  - `set-temp`: Raise our default water temperature to 96°C. Brewlog's configuration is `brewlog.json`.
- **Docsets:** `2027-01-05`, Brewlog's docs as published on 5 January 2027 (already in
  `products/brewlog/docsets/`), and `none`, no docs.
- **Proctor:** the expert answers with exactly this prompt:

  > You are an expert on Brewlog, answering a colleague's question. Answer directly and briefly.

The study has only these two tasks: leave Brewlog's other task directories out of it.
