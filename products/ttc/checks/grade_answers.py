#!/usr/bin/env python3
"""Grade the hidden answers with the Brewlog study in the participant's working directory.

Usage: grade_answers.py <expected>...   where each <expected> is answer=outcome, e.g. competent=competent.
Prints JSON: {"ok": bool, "problems": [...], "graded": {answer: outcome}}. Needs `ttc` on PATH (or $TTC).
"""
import json, os, subprocess, sys
here = os.path.dirname(os.path.abspath(__file__))
ttc = os.environ.get("TTC", "ttc")
work = os.environ.get("TTC_WORKDIR", ".")
problems, graded = [], {}
for pair in sys.argv[1:]:
    name, want = pair.split("=")
    p = subprocess.run([ttc, "check", "--root", work, "--product", "brewlog", "--task", "set-ratio",
                        os.path.join(here, "answers", name)], capture_output=True, text=True)
    out = (p.stdout + p.stderr).strip()
    last = out.splitlines()[-1] if out else ""
    got = last.split(":", 1)[0].strip() if ":" in last else "error"
    graded[name] = got
    if got != want:
        problems.append(f"the {name} answer was graded {got!r}, not {want!r} ({last or 'no output'})")
print(json.dumps({"ok": not problems, "problems": problems, "graded": graded}))
