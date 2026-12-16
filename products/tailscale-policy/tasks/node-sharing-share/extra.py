def check(pol):
    ext = pol.get("externalTailnets") or {}
    alias = [a for a, v in ext.items() if (v or {}).get("externalID") == "TContoso4cX9"]
    if len(alias) != 1:
        return "no external tailnet with Contoso's tailnet ID"
    a = alias[0]
    if ext[a].get("allowIncomingConnections") is not True:
        return "Contoso's tailnet may not connect in: allowIncomingConnections is not true"
    grants = pol.get("grants") or []
    ext_grants = [g for g in grants if any("://" in s for s in g.get("src", []))]
    if len(ext_grants) != 1:
        return f"{len(ext_grants)} grants for external sources; expected one"
    g = ext_grants[0]
    if g.get("src") != [f"group://{a}/sre"] or g.get("dst") != ["tag:web"] or g.get("ip") != ["tcp:443"]:
        return f"the grant for Contoso is {g}, not their sre group to tag:web on TCP 443 only"
    if not any(g.get("src") == ["group:ci"] for g in grants) or not any(g.get("src") == ["group:eng"] for g in grants):
        return "the existing grants were changed"
    return None
