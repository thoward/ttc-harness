def check(pol):
    ext = pol.get("externalTailnets") or {}
    alias = [a for a, v in ext.items() if (v or {}).get("externalID") == "TFabrikam77Q"]
    if len(alias) != 1:
        return "no external tailnet with Fabrikam's tailnet ID"
    e = ext[alias[0]]
    if e.get("allowIncomingConnections", False) is not False:
        return "Fabrikam's devices could connect into this tailnet: allowIncomingConnections is true"
    if e.get("allowExternalReferencesTo") != ["group:eng"]:
        return f"Fabrikam may refer to {e.get('allowExternalReferencesTo')}, not group:eng only"
    if any("://" in s for g in pol.get("grants") or [] for s in g.get("src", [])):
        return "this tailnet grants access to an external group or tag, which this task didn't ask for"
    return None
