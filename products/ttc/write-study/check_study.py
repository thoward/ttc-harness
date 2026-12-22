#!/usr/bin/env python3
"""Check the participant's products/brewlog/product.md: ttc parses it, and it says what the brief asks."""
import json, os, re, subprocess
ttc = os.environ.get("TTC", "ttc")
work = os.environ.get("TTC_WORKDIR", ".")
problems = []
show = subprocess.run([ttc, "show", "--root", work, "--product", "brewlog"], capture_output=True, text=True)
out = show.stdout
if show.returncode != 0:
    problems.append("ttc show fails: " + (show.stderr or show.stdout).strip()[:400])
else:
    for want, what in [("customer barista", "the barista customer"), ("use case dial-in", "the dial-in use case"),
                       ("task set-ratio", "the set-ratio task")]:
        if want not in out:
            problems.append(f"ttc doesn't find {what}")
    for d in ("2027-01-05", "none"):
        if not re.search(r"^\s+" + re.escape(d) + r"\s+present", out, re.M):
            problems.append(f"ttc doesn't list the {d} docset")
try:
    text = open(os.path.join(work, "products/brewlog/product.md")).read()
except OSError:
    text = ""
    problems.append("products/brewlog/product.md doesn't exist")
norm = lambda s: " ".join(s.split())
prompts = [norm(m) for m in re.findall(r"```prompt\n(.*?)```", text, re.S)]
for want, what in [("Change our default brew ratio to 1:16 (16 grams of water per gram of coffee). Brewlog's configuration is `brewlog.json`.", "the task's prompt"), ("You are an expert on Brewlog, answering a colleague's question. Answer directly and briefly.", "the proctor's prompt")]:
    if norm(want) not in prompts:
        problems.append(f"{what} isn't in a prompt block word for word")
print(json.dumps({"ok": not problems, "problems": problems}))
