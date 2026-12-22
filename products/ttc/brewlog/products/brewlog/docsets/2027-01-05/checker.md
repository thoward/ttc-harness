# brewlog-check

`brewlog-check` checks a configuration file without changing it:

```sh
brewlog-check brewlog.json
```

It prints the result as JSON, and exits with 0 if the configuration is valid, 1 if it isn't, and 2
if it can't read the file.

```json
{"valid": false, "errors": ["recipes[1] (cold-brew): grind must be one of extra-fine, fine, medium-fine, medium, coarse"]}
```
