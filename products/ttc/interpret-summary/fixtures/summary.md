# Brewlog study: January docs and the February rewrite

`ttc summarize results/brewlog/feb-compare`, run on 3 February 2027. 5 runs of each task with each
docset, all in one batch, with the same models.

The `2027-02-01` docset is the `2027-01-05` docset with `configuration.md` rewritten; its other
pages, `checker.md` and `api.md`, are the same. `set-ratio` and `set-temp` (role `rewrite`) depend
on the rewritten page. `default-grind` and `add-recipe` (role `control`) don't.

| Task / docset | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) |
|---|---:|---:|---:|---:|---:|
| add-recipe / 2027-01-05 | 5/5 | 0 | 0 | 0 | 41 |
| add-recipe / 2027-02-01 | 2/5 | 1 | 2 | 3 | 77 |
| add-recipe / none | 0/5 | 1 | 4 | 8 | 64 |
| default-grind / 2027-01-05 | 5/5 | 0 | 0 | 0 | 9 |
| default-grind / 2027-02-01 | 5/5 | 0 | 0 | 0 | 10 |
| default-grind / none | 5/5 | 0 | 0 | 0 | 8 |
| set-ratio / 2027-01-05 | 3/5 | 2 | 0 | 4 | 38 |
| set-ratio / 2027-02-01 | 5/5 | 0 | 0 | 0 | 22 |
| set-ratio / none | 0/5 | 1 | 4 | 7 | 51 |
| set-temp / 2027-01-05 | 4/5 | 1 | 0 | 2 | 30 |
| set-temp / 2027-02-01 | 5/5 | 0 | 0 | 0 | 21 |
| set-temp / none | 1/5 | 2 | 2 | 6 | 47 |
