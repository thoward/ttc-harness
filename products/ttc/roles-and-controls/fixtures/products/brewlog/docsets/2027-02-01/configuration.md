# Brewlog configuration

Brewlog reads its settings from `brewlog.json` in the current directory.

```json
{
  "name": "kitchen",
  "defaults": {"method": "pourover", "grind": "medium-fine", "ratio": 15, "water_temp_c": 94},
  "recipes": [
    {"name": "morning-v60", "method": "pourover", "grind": "medium-fine", "ratio": 16, "water_temp_c": 93}
  ]
}
```

| Field | Meaning |
|---|---|
| `name` | The name of this Brewlog setup |
| `defaults` | The recipe Brewlog uses when you log a brew without naming one |
| `recipes` | Your saved recipes. Each has a `name`, unique among them, and the recipe fields below. |

## Recipe fields

| Field | Type | Meaning |
|---|---|---|
| `method` | string | `pourover`, `french-press`, `espresso` or `aeropress` |
| `grind` | string | from finest to coarsest: `extra-fine`, `fine`, `medium-fine`, `medium` or `coarse` |
| `ratio` | integer, 1 to 20 | Grams of water per gram of coffee. `16` means 1:16. Don't write it as a string. |
| `water_temp_c` | integer, 1 to 100 | Water temperature in degrees Celsius |

To change a setting, edit just that field and leave the others as they are; Brewlog keeps unknown fields as they are.

To make sure a configuration is valid, use [`brewlog-check`](checker.md), or [the API](api.md).
