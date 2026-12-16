MSG = 'Update macOS and Tailscale, then reconnect. Questions: #it-help'


def check(pol):
    p = (pol.get("postures") or {}).get("posture:financeMac")
    if not isinstance(p, dict):
        return "posture:financeMac is not in the object syntax, so it can't have failure behavior"
    if sorted(p.get("assertions") or []) != sorted(["node:os == 'macos'", "node:tsVersion >= '1.80'"]):
        return "posture:financeMac's assertions changed"
    f = p.get("onFailure") or {}
    if sorted(f.get("showAlerts") or []) != ["badge-in-console", "warn-in-client"]:
        return f"posture:financeMac's alerts are {f.get('showAlerts')}, not a client warning and a console badge only"
    if (f.get("endUserMessage") or "").strip() != MSG:
        return "posture:financeMac's message to the user is not the one asked for"
    return None
