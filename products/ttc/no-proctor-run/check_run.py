#!/usr/bin/env python3
"""Check the ttc command in run.sh: right subcommand, flags that exist, and the run the task asks for."""
import json, os, shlex
work = os.environ.get("TTC_WORKDIR", ".")
known = {"product", "task", "docset", "reps", "parallel", "out", "batch", "root", "participant-model",
         "proctor-model", "proctor", "participant", "participant-id", "workdir"}
problems = []
try:
    lines = open(os.path.join(work, "run.sh")).read().replace("\\\n", " ").splitlines()
except OSError:
    lines = []
cmds = []
for line in lines:
    try:
        words = shlex.split(line, comments=True)
    except ValueError:
        continue
    if words and os.path.basename(words[0]) == "ttc":
        cmds.append(words[1:])
if len(cmds) != 1:
    problems.append(f"run.sh has {len(cmds)} ttc commands; it should have one")
else:
    args = cmds[0]
    if not args or args[0] != "run":
        problems.append("the command isn't `ttc run`")
    flags, i = {}, 1
    while i < len(args):
        a = args[i]
        if not a.startswith("-"):
            problems.append(f"unexpected argument {a!r}"); i += 1; continue
        name = a.lstrip("-")
        if "=" in name:
            name, val = name.split("=", 1)
        elif i + 1 < len(args) and not args[i + 1].startswith("-"):
            val = args[i + 1]
            i += 1
        else:
            val = ""
        i += 1
        if name not in known:
            problems.append(f"ttc run has no --{name} flag")
        flags[name] = val
    want = {"product": lambda v: v == "brewlog",
            "task": lambda v: v in ("all", "set-ratio"),
            "docset": lambda v: sorted(v.split(",")) == ["2027-01-05", "none"],
            "reps": lambda v: v == "5",
            "proctor": lambda v: v == "none",
            "batch": lambda v: v == "docs-only"}
    for name, ok in want.items():
        if name not in flags:
            problems.append(f"--{name} is missing")
        elif not ok(flags[name]):
            problems.append(f"--{name} is {flags[name]!r}")
print(json.dumps({"ok": not problems, "problems": problems}))
