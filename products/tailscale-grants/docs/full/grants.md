# Grants syntax reference

Source: adapted from Tailscale's public documentation at
https://tailscale.com/kb/1337/policy-syntax and https://tailscale.com/docs/reference/syntax/grants
(fetched 14 Dec 2026).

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
      "srcPosture": ["<list-of-posture-conditions>"],
      "via": ["<list-of-routing-devices>"]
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
- **via** (optional): array of tags specifying routing devices (exit nodes, subnet routers, app connectors) that traffic must pass through. When `via` is set, traffic must be routed through one of the listed tagged devices — direct connections and other routing paths are not permitted. Can be omitted, empty, or null for unrestricted routing (any path allowed).

All fields except `app` are arrays. Grants use an implied accept action with deny-by-default enforcement. Multiple matching grants produce a union of capabilities, not an override.
