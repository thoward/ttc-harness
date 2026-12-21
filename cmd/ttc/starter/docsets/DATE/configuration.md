# Configuring a widget

A widget reads its settings from `widget.json`.

| Key | Type | Meaning |
|---|---|---|
| `name` | string | The widget's name. |
| `geometry.span` | integer, 1 to 12 | The widget's size, in grid units. |
| `geometry.anchor` | `"start"` or `"end"` | Which edge the widget sticks to. Default `"start"`. |

To make a widget bigger, raise `geometry.span`.
