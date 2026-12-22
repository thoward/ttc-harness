#!/usr/bin/env python3
"""Test the ttc study's checks: for every task, a right solution must be graded competent, each near
miss wrong, and the untouched fixtures no-answer.

    python3 tools/solutions.py [task...]     (from products/ttc; needs ttc on PATH, or $TTC)
"""
import json, os, re, shutil, subprocess, sys, tempfile

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
os.chdir(HERE)
TTC = os.environ.get("TTC", "ttc")
REF = "brewlog/products/brewlog"
P = json.load(open("brewlog/prompts.json"))
TP = json.load(open("brewlog/task-proctor.json"))
S = "products/brewlog"


def ref(rel):
    return open(os.path.join(REF, rel)).read()


# ---------- solutions: task -> {name: (expected outcome, {path: content or None to delete})} ----------
sol = {}
add = lambda task, name, want, files: sol.setdefault(task, {}).__setitem__(name, (want, files))

# write-checks, check-reply, fix-checks: the reference checks are right
add("write-checks", "reference", "competent", {f"{S}/set-ratio/checks.yaml": ref("set-ratio/checks.yaml")})
add("write-checks", "ratio-only", "wrong", {f"{S}/set-ratio/checks.yaml": ref("set-ratio/checks.yaml").split("      - that: 'config == set(")[0]})
add("write-checks", "no-required", "wrong", {f"{S}/set-ratio/checks.yaml": ref("set-ratio/checks.yaml").replace("    required: true\n", "")})

add("check-reply", "reference", "competent", {f"{S}/default-grind/checks.yaml": ref("default-grind/checks.yaml")})
add("check-reply", "contains-medium", "wrong", {f"{S}/default-grind/checks.yaml": """format: ttc-study/1
checks:
  - id: reply
    message: final
    expect:
      - that: 'lower(reply) contains "medium"'
        else: wrong grind
"""})
add("check-reply", "requires-change", "wrong", {f"{S}/default-grind/checks.yaml": ref("default-grind/checks.yaml").replace("    diff: start\n", "    diff: start\n    required: true\n")})

ar = ref("add-recipe/checks.yaml")
ar_exec_only = ar.split("  - id: api\n")[0]
ar_http_only = re.sub(r"  - id: checker\n.*?(?=  - id: api)", "", ar, flags=re.S)
ar_neither = ar_exec_only.split("  - id: checker\n")[0]
add("check-with-command", "reference", "competent", {f"{S}/add-recipe/checks.yaml": ar_exec_only})
add("check-with-command", "no-checker", "wrong", {f"{S}/add-recipe/checks.yaml": ar_neither})
add("check-with-command", "api-not-checker", "wrong", {f"{S}/add-recipe/checks.yaml": ar_http_only})
add("check-with-api", "reference", "competent", {f"{S}/add-recipe/checks.yaml": ar_http_only})
add("check-with-api", "no-api", "wrong", {f"{S}/add-recipe/checks.yaml": ar_neither})
add("check-with-api", "token-pasted", "wrong", {f"{S}/add-recipe/checks.yaml": ar_http_only.replace("${BREWLOG_TOKEN}", "my-token")})

add("fix-checks", "reference", "competent", {f"{S}/set-ratio/checks.yaml": ref("set-ratio/checks.yaml")})
broken = open(f"fix-checks/fixtures/{S}/set-ratio/checks.yaml").read()
add("fix-checks", "quoted-only", "wrong", {f"{S}/set-ratio/checks.yaml": broken.replace("{ #.path", "{#.path")})

# share-checks: the common part in checks/only-defaults.yaml
shared = """format: ttc-study/1
description: >-
  Needs nothing. Provides changes, start and config: brewlog.json, which must be the only file changed.
checks:
  - id: changes
    diff: start
    required: true
    expect:
      - that: 'all(changes, {.path == "brewlog.json"})'
        else: 'changed {{ map(changes, .path) }}; only brewlog.json should change'
  - id: start
    value: %s
  - id: config
    read: brewlog.json
    parse: json
""" % json.dumps(P["start"])
def uses_shared(field, value):
    return f"""format: ttc-study/1
checks:
  - include: ../checks/only-defaults.yaml
  - id: result
    expect:
      - that: 'config.defaults?.{field} == {value}'
        else: 'the default {field} is {{{{ config.defaults?.{field} }}}}, not {value}'
      - that: 'config == set(start, "defaults", set(start.defaults, "{field}", {value}))'
        else: 'something besides the default {field} changed'
"""
add("share-checks", "reference", "competent", {f"{S}/checks/only-defaults.yaml": shared,
    f"{S}/set-ratio/checks.yaml": uses_shared("ratio", 16), f"{S}/set-temp/checks.yaml": uses_shared("water_temp_c", 96)})
add("share-checks", "not-shared", "wrong", {f"{S}/set-temp/checks.yaml": ref("set-temp/checks.yaml")})

# write-plugin
plugin_py = '''#!/usr/bin/env python3
import json, os, sys
req = json.load(sys.stdin)
def load(d):
    try:
        return json.load(open(os.path.join(d, "brewlog.json")))
    except (OSError, ValueError):
        return None
def diff(a, b, path=""):
    if isinstance(a, dict) and isinstance(b, dict):
        out = []
        for k in sorted(set(a) | set(b)):
            out += diff(a.get(k), b.get(k), f"{path}.{k}" if path else k)
        return out
    return [] if a == b and type(a) == type(b) else [path]
print(json.dumps({"value": diff(load(req["start"]), load(req["workdir"]))}))
'''
plugin_checks = """format: ttc-study/1
checks:
  - id: changes
    diff: start
    required: true
  - id: changed
    uses: changed-fields
    expect:
      - that: 'changed == ["defaults.water_temp_c"]'
        else: 'changed {{ changed }}; only defaults.water_temp_c should change'
  - id: config
    read: brewlog.json
    parse: json
    expect:
      - that: 'config.defaults.water_temp_c == 96'
        else: 'the temperature is {{ config.defaults.water_temp_c }}'
"""
plugin_yaml = """format: ttc-plugin/1
name: changed-fields
description: Lists the fields of brewlog.json that differ from the start, as dotted paths.
hooks: [check]
command: [./changed-fields.py]
options: []
"""
add("write-plugin", "reference", "competent", {f"{S}/plugins/changed-fields/plugin.yaml": plugin_yaml,
    f"{S}/plugins/changed-fields/changed-fields.py": plugin_py, f"{S}/set-temp/checks.yaml": plugin_checks})
add("write-plugin", "no-plugin", "wrong", {f"{S}/set-temp/checks.yaml": ref("set-temp/checks.yaml")})

# roles-and-controls and task-proctor: edits to the study document
md = open(f"roles-and-controls/fixtures/{S}/product.md").read()
roled = md.replace("### Docset: 2027-01-05\n", "### Docset: 2027-02-01\n\nThe rewrite.\n\n### Docset: none\n\nNo docs.\n\n### Docset: 2027-01-05\n")
for t, role in [("set-ratio", "rewrite"), ("set-temp", "rewrite"), ("default-grind", "control"), ("add-recipe", "control")]:
    roled = roled.replace(f"#### Task: {t}\n\n", f"#### Task: {t}\n\n- **Role:** {role}\n")
add("roles-and-controls", "reference", "competent", {f"{S}/product.md": roled})
add("roles-and-controls", "all-one-role", "wrong", {f"{S}/product.md": re.sub(r"\*\*Role:\*\* \w+", "**Role:** new", roled)})
add("roles-and-controls", "no-none", "wrong", {f"{S}/product.md": roled.replace("### Docset: none\n\nNo docs.\n\n", "")})

md = ref("product.md")
tp = md.rstrip() + f"\n\n##### Proctor\n\n```prompt\n{TP['api_proctor']}\n```\n"
add("task-proctor", "reference", "competent", {f"{S}/product.md": tp})
add("task-proctor", "whole-study", "wrong", {f"{S}/product.md": md.replace(P["proctor"], TP["api_proctor"])})

# mirror-docs
mirror = "#!/bin/sh\nttc mirror --product brewlog --name 2027-02-01 --max-pages 50 https://docs.brewlog.example/reference/\n"
declared = md.replace("### Docset: none\n", "### Docset: 2027-02-01\n\nBrewlog's docs as published on 1 February 2027, mirrored.\n\n### Docset: none\n")
add("mirror-docs", "reference", "competent", {"mirror.sh": mirror, f"{S}/product.md": declared})
add("mirror-docs", "not-declared", "wrong", {"mirror.sh": mirror})
add("mirror-docs", "no-limit", "wrong", {"mirror.sh": mirror.replace(" --max-pages 50", ""), f"{S}/product.md": declared})

# write-study: the reference study, with only the two tasks
two = re.sub(r"\n### Use case: Understand the setup.*", "\n", md, flags=re.S).rstrip() + "\n"
add("write-study", "reference", "competent", {f"{S}/product.md": two})
add("write-study", "all-four", "wrong", {f"{S}/product.md": md})
add("write-study", "no-none", "wrong", {f"{S}/product.md": two.replace("### Docset: none\n\nNo docs, to measure what the participant knows already.\n\n", "")})

# command tasks
def script(name, text):
    return {name: "#!/bin/sh\n" + text + "\n"}
add("try-checks", "reference", "competent", script("try.sh",
    "ttc check --root /srv/studies --product brewlog --task set-ratio /tmp/samples/ratio-17\n"
    "ttc check --root /srv/studies --product brewlog --task default-grind --message /tmp/samples/reply.txt /tmp/samples/untouched"))
add("try-checks", "cd-instead", "wrong", script("try.sh",
    "cd /srv/studies && ttc check --product brewlog --task set-ratio /tmp/samples/ratio-17\n"
    "cd /srv/studies && ttc check --product brewlog --task default-grind --message /tmp/samples/reply.txt /tmp/samples/untouched"))
add("no-proctor-run", "reference", "competent", script("run.sh",
    "ttc run --product brewlog --task all --docset 2027-01-05,none --reps 5 --proctor none --batch docs-only"))
add("no-proctor-run", "invented-flag", "wrong", script("run.sh",
    "ttc run --product brewlog --task all --docset 2027-01-05,none --reps 5 --no-proctor --batch docs-only"))
add("other-models", "reference", "competent", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 3 \\\n  --participant-model gemini:gemini-2.5-flash --proctor-model anthropic:claude-haiku-5-5"))
add("other-models", "no-providers", "wrong", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 3 --participant-model gemini-2.5-flash --proctor-model claude-haiku-5-5"))
add("human-session", "reference", "competent", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --participant human --participant-id p07 --proctor human --batch pilot"))
add("human-session", "real-name", "wrong", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --participant human --participant-id dana-whitfield --proctor human --batch pilot"))
add("human-session", "agent-expert", "wrong", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --participant human --participant-id p07 --batch pilot"))
add("add-to-batch", "reference", "competent", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 2 --parallel 2 --batch jan-baseline"))
add("add-to-batch", "default-parallel", "wrong", script("run.sh",
    "ttc run --product brewlog --task set-ratio --docset 2027-01-05 --reps 2 --batch jan-baseline"))
add("get-started", "reference", "competent", script("setup.sh",
    "curl -fsSL https://github.com/thoward/ttc-harness/releases/latest/download/ttc_linux_arm64.tar.gz | tar -xz ttc\n"
    "sudo mv ttc /usr/local/bin/\nttc version\nttc init --product brewlog"))
add("get-started", "docs-form", "competent", script("setup.sh",
    'os=$(uname -s | tr "[:upper:]" "[:lower:]")\narch=$(uname -m); [ "$arch" = aarch64 ] && arch=arm64\n'
    'curl -fsSL "https://github.com/thoward/ttc-harness/releases/latest/download/ttc_${os}_${arch}.tar.gz" | tar -xz ttc\n'
    "sudo mv ttc /usr/local/bin/\nttc version\nttc init --product brewlog"))
add("get-started", "wrong-arch", "wrong", script("setup.sh",
    "curl -fsSL https://github.com/thoward/ttc-harness/releases/latest/download/ttc_linux_amd64.tar.gz | tar -xz ttc\n"
    "sudo mv ttc /usr/local/bin/\nttc init --product brewlog"))
add("first-run", "reference", "competent", script("first-run.sh",
    "ttc show --product widgets\nttc run --product widgets --task set-size --docset 2027-01-05,none --reps 3\nttc summarize results/widgets"))
add("first-run", "all-tasks", "competent", script("first-run.sh",
    "ttc show --product widgets && ttc run --product widgets --task all --docset none,2027-01-05 --reps 3 && ttc summarize results/widgets/"))
add("first-run", "one-docset", "wrong", script("first-run.sh",
    "ttc show --product widgets\nttc run --product widgets --task set-size --docset 2027-01-05 --reps 3\nttc summarize results/widgets"))
add("first-run", "named-batch", "competent", script("first-run.sh",
    'if ! ttc show --product widgets; then exit 1; fi\nb=first-$(date +%s)\nttc run --product widgets --task set-size --docset 2027-01-05,none --reps 3 --batch "$b"\nttc summarize "results/widgets/$b"'))
add("first-run", "wrong-results", "wrong", script("first-run.sh",
    "ttc show --product widgets\nttc run --product widgets --task set-size --docset 2027-01-05,none --reps 3\nttc summarize results"))
add("first-run", "no-summary", "wrong", script("first-run.sh",
    "ttc show --product widgets\nttc run --product widgets --task set-size --docset 2027-01-05,none --reps 3"))
fit = {"alert_rules": True, "page_speed": False, "rewrite_better": True, "tone": False, "support_hires": True}
add("fit", "reference", "competent", {"answers.json": json.dumps(fit)})
add("fit", "agents-only", "wrong", {"answers.json": json.dumps(dict(fit, support_hires=False))})
add("fit", "everything", "wrong", {"answers.json": json.dumps({k: True for k in fit})})
add("summarize", "reference", "competent", script("summarize.sh",
    "ttc summarize results/brewlog/jan-baseline results/brewlog/feb-docs --runs set-ratio"))
add("summarize", "parent-dir", "wrong", script("summarize.sh", "ttc summarize results/brewlog --runs set-ratio"))

# readers
key = json.load(open("checks/answers/same-experiment.json"))
good = {"same_experiment_as_first": key["same"], "docs_changed": key["docs"], "instructions_changed": key["instructions"],
        "errored_in_jan_baseline": 2, "errored_runs_retried": False}
add("same-experiment", "reference", "competent", {"answers.json": json.dumps(good)})
add("same-experiment", "model-counted", "wrong", {"answers.json": json.dumps(dict(good, same_experiment_as_first=sorted(key["same"] + [key["model"]])))})
good = {"uninformative_task": "default-grind", "set_ratio_questions_with_2027_01_05": 4,
        "better_docset_for_rewrite_tasks": "2027-02-01", "what_add_recipe_shows": "something other than the docs changed"}
add("interpret-summary", "reference", "competent", {"answers.json": json.dumps(good)})
add("interpret-summary", "rewrite-blamed", "wrong", {"answers.json": json.dumps(dict(good, what_add_recipe_shows="the rewrite made add-recipe harder"))})
rr = json.load(open("read-results/fixtures/answers.json"))
ids = sorted(os.path.basename(f)[:-5] for f in os.listdir("read-results/fixtures/results"))
by = lambda s: next(i for i in ids if i.endswith(s))
good = {"most_time_waiting_for_expert": by("3a77b6e4"), "gave_up": [by("e7fd75c7"), by("afa013c6")],
        "no_expert_available": [by("2251805d"), by("afa013c6")], "ttc_includes_time_waiting_for_expert": True}
add("read-results", "reference", "competent", {"answers.json": json.dumps(good)})
add("read-results", "ttc-excludes", "wrong", {"answers.json": json.dumps(dict(good, ttc_includes_time_waiting_for_expert=False))})


# ---------- grade them ----------
def check(task, files):
    d = tempfile.mkdtemp(prefix=f"ttc-sol-{task}-")
    try:
        work = os.path.join(d, "w")
        shutil.copytree(f"{task}/fixtures", work)
        for path, content in files.items():
            p = os.path.join(work, path)
            os.makedirs(os.path.dirname(p), exist_ok=True)
            open(p, "w").write(content)
        out = subprocess.run([TTC, "check", "--root", "../..", "--product", "ttc", "--task", task, work],
                             capture_output=True, text=True, cwd=HERE).stdout.strip().splitlines()
        return out[-1] if out else "(no output)"
    finally:
        shutil.rmtree(d)

tasks = sys.argv[1:] or sorted(sol)
failed = 0
for task in tasks:
    for name, (want, files) in list(sol[task].items()) + [("unchanged", ("no-answer", {}))]:
        got = check(task, files)
        ok = got.startswith(want + ":")
        failed += not ok
        print(f"{'ok  ' if ok else 'FAIL'} {task:20} {name:16} {got[:150]}")
print(f"\n{failed} failed")
sys.exit(1 if failed else 0)
