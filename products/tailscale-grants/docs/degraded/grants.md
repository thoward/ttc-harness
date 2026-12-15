# Grants syntax reference

Source: adapted from Tailscale's public documentation at
https://tailscale.com/kb/1337/policy-syntax and https://tailscale.com/docs/reference/syntax/grants
(fetched 14 Dec 2026).

NOTE: this is the DEGRADED condition for a TTC/ILF comparison study — the `via` field has been
deliberately removed from both the schema and the field-rules list below, and nothing else has
been changed. This simulates a real documentation gap (a shipped feature whose docs lag behind).

Grants are Tailscale's next-generation access control policy syntax, combining network layer and
application layer capabilities into a shared syntax. Each grant only requires a source and a
destination; the action is an implied "accept."

## Basic structure

```json
{
  "grants": [
    {
      "src": ["<list-of-sources>"],
      "dst": ["<list-of-destinations>"],
      "ip": ["<list-of-ports-or-protocols>"],
      "app": {
        "<capability-identifier>": [
          { "<parameter-name>": "<parameter-value>" }
        ]
      },
      "srcPosture": ["<list-of-posture-conditions>"]
    }
  ]
}
```

## Field rules

- **src** (required): network sources initiating connections. Accepts devices, users, groups, IP ranges, tags, and autogroups.
- **dst** (required): endpoints accessible to sources. Same selector types as `src`, plus `svc:<serviceName>` and `autogroup:internet`.
- **ip** (conditional): network layer access via ports/protocols, e.g. `"tcp:5432"`. Must include this, the `app` field, or both.
- **app** (conditional): maps capability identifiers to parameter objects.
- **srcPosture** (optional): device posture conditions restricting source access.

All fields except `app` are arrays. Grants use an implied accept action with deny-by-default enforcement. Multiple matching grants produce a union of capabilities, not an override.
