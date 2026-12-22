# The Brewlog API

Brewlog Cloud's API validates configurations, for tools that can't run `brewlog-check`.

## Authentication

Send your API token as a bearer token, in every request:

```
Authorization: Bearer <token>
```

A request without a valid token gets `401`.

## `POST /v1/config/validate`

Validates a configuration. The request body is the configuration, as JSON (`Content-Type:
application/json`), exactly as in `brewlog.json`.

The response is `200`, with the result:

```json
{"valid": true, "errors": []}
```

`valid` is `false` if the configuration has problems, and `errors` lists them. A body that isn't JSON
gets `400`.
