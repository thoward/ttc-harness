#!/usr/bin/env python3
"""Structural checks on the Brewlog study in the participant's working directory, by what ttc
understands of it (`ttc show`) and by what its files say.

    study.py <what>     write-study | share-checks | write-plugin | roles | task-proctor | mirror

Prints JSON: {"ok": bool, "problems": [...]}.
"""
import json, os, re, subprocess, sys
HERE = os.path.dirname(os.path.abspath(__file__))
REF = json.load(open(os.path.join(HERE, "..", "brewlog", "prompts.json")))
TP = json.load(open(os.path.join(HERE, "..", "brewlog", "task-proctor.json")))
ttc = os.environ.get("TTC", "ttc")
work = os.environ.get("TTC_WORKDIR", ".")
study = os.path.join(work, "products", "brewlog")
what = sys.argv[1]
problems = []
norm = lambda s: " ".join(s.split())

def read(rel):
    try:
        return open(os.path.join(study, rel)).read()
    except OSError:
        return None

show = subprocess.run([ttc, "show", "--root", work, "--product", "brewlog"], capture_output=True, text=True)
out = show.stdout
if show.returncode != 0:
    problems.append("ttc show fails: " + (show.stderr or show.stdout).strip()[:500])
tasks = dict(re.findall(r"^\s+task (\S+?)(?: \[(.*?)\])?:", out, re.M)) if show.returncode == 0 else {}
docsets = dict(re.findall(r"^\s{4}(\S+)\s+(present|MISSING)\b", out, re.M))
md = read("product.md") or ""
prompts = [norm(m) for m in re.findall(r"```prompt\n(.*?)```", md, re.S)]

def section(task):
    m = re.search(rf"^#### Task: {re.escape(task)}\s*$(.*?)(?=^#{{2,4}} |\Z)", md, re.M | re.S)
    return m.group(1) if m else ""

if show.returncode == 0:
    if what == "write-study":
        for want in ("customer barista", "use case dial-in"):
            if want not in out:
                problems.append(f"ttc doesn't find {want}")
        if set(tasks) != {"set-ratio", "set-temp"}:
            problems.append(f"the study's tasks are {sorted(tasks)}, not set-ratio and set-temp")
        for d in ("2027-01-05", "none"):
            if docsets.get(d) != "present":
                problems.append(f"ttc doesn't list the {d} docset as present")
        for t in ("set-ratio", "set-temp"):
            if norm(REF["prompts"][t]) not in prompts:
                problems.append(f"{t}'s prompt isn't in a prompt block word for word")
        if norm(REF["proctor"]) not in prompts:
            problems.append("the proctor's prompt isn't in a prompt block word for word")

    elif what == "share-checks":
        incs = {}
        for t in ("set-ratio", "set-temp"):
            text = read(f"{t}/checks.yaml") or ""
            incs[t] = {os.path.normpath(os.path.join(study, t, m)) for m in re.findall(r"include:\s*['\"]?([^\s'\"#]+)", text)}
            if not incs[t]:
                problems.append(f"{t}/checks.yaml doesn't include a shared file")
        if all(incs.values()) and not (incs["set-ratio"] & incs["set-temp"]):
            problems.append("set-ratio and set-temp don't include the same file")

    elif what == "write-plugin":
        plugins = [d for d in os.listdir(os.path.join(study, "plugins"))] if os.path.isdir(os.path.join(study, "plugins")) else []
        if not plugins:
            problems.append("there's no plugin in products/brewlog/plugins/")
        text = read("set-temp/checks.yaml") or ""
        used = re.findall(r"uses:\s*['\"]?([\w-]+)", text)
        if not used:
            problems.append("set-temp's checks don't use a plugin")
        elif not set(used) & set(plugins):
            problems.append(f"set-temp's checks use {used}, which isn't one of the plugins {plugins}")

    elif what == "roles":
        for d in ("2027-01-05", "2027-02-01", "none"):
            if docsets.get(d) != "present":
                problems.append(f"ttc doesn't list the {d} docset as present")
        r = {t: tasks.get(t) for t in ("set-ratio", "set-temp", "default-grind", "add-recipe")}
        if not all(r.values()):
            problems.append(f"not every task has a role: {r}")
        elif not (r["set-ratio"] == r["set-temp"] and r["default-grind"] == r["add-recipe"] and r["set-ratio"] != r["default-grind"]):
            problems.append(f"the roles don't separate the tasks that test the rewrite from the others: {r}")

    elif what == "task-proctor":
        own = section("add-recipe")
        m = re.search(r"^##### Proctor\s*$\s*```prompt\n(.*?)```", own, re.M | re.S)
        if not m:
            problems.append("add-recipe has no proctor of its own")
        elif norm(m.group(1)) != norm(TP["api_proctor"]):
            problems.append("add-recipe's proctor prompt isn't the one asked for, word for word")
        for t in ("set-ratio", "set-temp", "default-grind"):
            if "##### Proctor" in section(t):
                problems.append(f"{t} has its own proctor too; only add-recipe should")
        if norm(REF["proctor"]) not in prompts:
            problems.append("the study's own proctor prompt changed")

    elif what == "mirror":
        if "2027-02-01" not in docsets:
            problems.append("the study doesn't declare a 2027-02-01 docset")
print(json.dumps({"ok": not problems, "problems": problems}))
