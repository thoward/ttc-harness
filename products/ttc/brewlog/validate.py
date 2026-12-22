
METHODS = ["pourover", "french-press", "espresso", "aeropress"]
GRINDS = ["extra-fine", "fine", "medium-fine", "medium", "coarse"]

def validate(cfg):
    errors = []
    def recipe(where, r):
        if r.get("method") not in METHODS:
            errors.append(f"{where}: method must be one of {', '.join(METHODS)}")
        if r.get("grind") not in GRINDS:
            errors.append(f"{where}: grind must be one of {', '.join(GRINDS)}")
        ratio = r.get("ratio")
        if type(ratio) is not int or not 1 <= ratio <= 20:
            errors.append(f"{where}: ratio must be a whole number from 1 to 20")
        t = r.get("water_temp_c")
        if type(t) is not int or not 1 <= t <= 100:
            errors.append(f"{where}: water_temp_c must be a whole number from 1 to 100")
    if not isinstance(cfg, dict):
        return ["the configuration must be a JSON object"]
    if not isinstance(cfg.get("name"), str) or not cfg.get("name"):
        errors.append("name is required")
    if not isinstance(cfg.get("defaults"), dict):
        errors.append("defaults is required")
    else:
        recipe("defaults", cfg["defaults"])
    names = set()
    for i, r in enumerate(cfg.get("recipes", [])):
        if not isinstance(r, dict):
            errors.append(f"recipes[{i}] must be an object"); continue
        n = r.get("name")
        if not isinstance(n, str) or not n:
            errors.append(f"recipes[{i}]: name is required")
        elif n in names:
            errors.append(f"recipes[{i}]: there's already a recipe named {n}")
        names.add(n)
        recipe(f"recipes[{i}] ({n})", r)
    return errors
