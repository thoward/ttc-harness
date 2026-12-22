# Brewlog configuration

Brewlog reads its settings from `brewlog.json` in the current directory.

## `defaults`

The recipe Brewlog uses when you log a brew without naming one.

| Field | Type | Meaning |
|---|---|---|
| `method` | string | `pourover`, `french-press` or `espresso` |
| `grind` | string | `fine`, `medium-fine`, `medium` or `coarse` |
| `ratio` | integer | Grams of water per gram of coffee. `16` means 1:16. Don't write it as a string. |
| `water_temp_c` | integer | Water temperature in degrees Celsius |

Change one field without touching the others; Brewlog keeps unknown fields as they are.
