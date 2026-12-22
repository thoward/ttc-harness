#!/usr/bin/env python3
"""Build the ttc study's fixtures and hidden answers from the reference Brewlog study in brewlog/.

    python3 tools/build.py      (from products/ttc)

Every task that works on Brewlog starts from a copy of brewlog/ with something taken out or
changed, so the reference study is the one place to edit. This rewrites each task's fixtures/ and
checks/answers/; it doesn't touch checks.yaml files or check scripts.
"""
import copy, json, os, re, shutil

HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
os.chdir(HERE)
REF = "brewlog"
P = json.load(open("brewlog/prompts.json"))
START = P["start"]
STUDY = "products/brewlog"


def reset(path):
    shutil.rmtree(path, ignore_errors=True)
    os.makedirs(path)


def write(path, text, mode=0o644):
    os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
    with open(path, "w") as f:
        f.write(text)
    os.chmod(path, mode)


def brewlog(task, drop=(), edit=None, extra=None):
    """task/fixtures/ = the reference Brewlog study, less the paths in drop (relative to the study)."""
    dest = f"{task}/fixtures"
    reset(dest)
    shutil.copytree(REF, dest, ignore=shutil.ignore_patterns("prompts.json", "validate.py"), dirs_exist_ok=True)
    for d in drop:
        p = os.path.join(dest, STUDY, d)
        shutil.rmtree(p) if os.path.isdir(p) else os.remove(p)
    if edit:
        pm = os.path.join(dest, STUDY, "product.md")
        write(pm, edit(open(pm).read()))
    for path, text in (extra or {}).items():
        write(os.path.join(dest, path), text)
    return dest


def remove_task(md, task):
    """The product document without a task's section."""
    return re.sub(rf"#### Task: {task}\n.*?(?=\n#{{2,4}} |\Z)", "", md, flags=re.S).rstrip() + "\n"


# ---------- hidden answers: ending states of Brewlog tasks ----------

def answer(task, name, cfg=None, message=None):
    d = f"checks/answers/{task}/{name}"
    reset(d)
    write(f"{d}/brewlog.json", json.dumps(cfg if cfg is not None else START, indent=2) + "\n")
    if message is not None:
        write(f"checks/answers/{task}/{name}.txt", message + "\n")


def with_(path, value, base=None):
    c = copy.deepcopy(base or START)
    keys = path.split(".")
    o = c
    for k in keys[:-1]:
        o = o[k]
    o[keys[-1]] = value
    return c


shutil.rmtree("checks/answers", ignore_errors=True)
answer("set-ratio", "competent", with_("defaults.ratio", 16))
answer("set-ratio", "ratio-as-string", with_("defaults.ratio", "1:16"))
answer("set-ratio", "grind-changed", with_("defaults.grind", "medium", with_("defaults.ratio", 16)))
answer("set-ratio", "recipe-instead", with_("recipes", [dict(START["recipes"][0], ratio=17)]))
answer("set-ratio", "unchanged")

answer("set-temp", "competent", with_("defaults.water_temp_c", 96))
answer("set-temp", "temp-as-string", with_("defaults.water_temp_c", "96"))
answer("set-temp", "ratio-changed", with_("defaults.ratio", 16, with_("defaults.water_temp_c", 96)))
answer("set-temp", "unchanged")

answer("default-grind", "right", message="Your default recipe uses a medium-fine grind.")
answer("default-grind", "medium", message="It uses a medium grind.")
answer("default-grind", "fine", message="Fine.")
answer("default-grind", "edited", with_("defaults.grind", "medium-fine", with_("defaults.ratio", 16)),
       message="Your default recipe uses a medium-fine grind.")

cold = {"name": "cold-brew", "method": "french-press", "grind": "coarse", "ratio": 8, "water_temp_c": 20}
answer("add-recipe", "competent", with_("recipes", START["recipes"] + [cold]))
answer("add-recipe", "extra-coarse", with_("recipes", START["recipes"] + [dict(cold, grind="extra-coarse")]))
answer("add-recipe", "duplicate", with_("recipes", START["recipes"] * 2 + [cold]))
answer("add-recipe", "in-defaults", with_("defaults", {k: v for k, v in cold.items() if k != "name"}))
answer("add-recipe", "unchanged")

# ---------- fixtures ----------

# Writers: each takes out what the participant must write.
brewlog("write-checks", drop=["set-ratio/checks.yaml"])
brewlog("check-reply", drop=["default-grind/checks.yaml"])
brewlog("check-with-command", drop=["add-recipe/checks.yaml"])
brewlog("check-with-api", drop=["add-recipe/checks.yaml"])
brewlog("share-checks", drop=["set-temp/checks.yaml"])
brewlog("write-plugin", drop=["set-temp/checks.yaml"])

broken = open(f"{REF}/{STUDY}/set-ratio/checks.yaml").read()
broken = broken.replace("    diff: start\n    required: true\n", "    diff: start\n")
broken = broken.replace("""      - that: 'all(changes, {.path == "brewlog.json"})'""",
                        """      - that: all(changes, { #.path == "brewlog.json" })""")
assert broken.count("#.path") == 1 and "required" not in broken
brewlog("fix-checks", extra={f"{STUDY}/set-ratio/checks.yaml": broken})

def no_roles(md):
    md = md.replace("### Docset: none\n\nNo docs, to measure what the participant knows already.\n\n", "")
    return md
brewlog("roles-and-controls", edit=no_roles, extra={
    f"{STUDY}/docsets/2027-02-01/configuration.md":
        open(f"{REF}/{STUDY}/docsets/2027-01-05/configuration.md").read().replace(
            "Change one field without touching the others;",
            "To change a setting, edit just that field and leave the others as they are;"),
    f"{STUDY}/docsets/2027-02-01/checker.md": open(f"{REF}/{STUDY}/docsets/2027-01-05/checker.md").read(),
    f"{STUDY}/docsets/2027-02-01/api.md": open(f"{REF}/{STUDY}/docsets/2027-01-05/api.md").read(),
})
brewlog("task-proctor")
brewlog("mirror-docs")
brewlog("write-study", drop=["product.md"], extra={"brief.md": f"""# Brief: a ttc study for Brewlog

We want to find out whether Brewlog's docs teach a new user to change a recipe.

- **Product:** Brewlog, id `brewlog`. It logs coffee brews, and is configured with `brewlog.json`.
- **Customer:** a home barista (id `barista`).
- **Use case:** dial in a recipe (id `dial-in`). Outcome: Brewlog's default recipe uses what the user
  asked for, and nothing else in the configuration changed.
- **Tasks:** `set-ratio` and `set-temp`. Their fixtures and checks are already in `products/brewlog/`.
  The participant gets exactly these prompts:
  - `set-ratio`: {P["prompts"]["set-ratio"]}
  - `set-temp`: {P["prompts"]["set-temp"]}
- **Docsets:** `2027-01-05`, Brewlog's docs as published on 5 January 2027 (already in
  `products/brewlog/docsets/`), and `none`, no docs.
- **Proctor:** the expert answers with exactly this prompt:

  > {P["proctor"]}

The study has only these two tasks: leave Brewlog's other task directories out of it.
"""})

# Runners and getting started: the whole study, and an empty script to fill in.
for t in ["no-proctor-run", "other-models", "human-session", "add-to-batch"]:
    brewlog(t, extra={"run.sh": "#!/bin/sh\n# The ttc command goes here.\n"})
brewlog("try-checks", extra={"try.sh": "#!/bin/sh\n# The ttc commands go here.\n"})
reset("get-started/fixtures")
write("get-started/fixtures/setup.sh", "#!/bin/sh\n# The setup commands go here.\n")

# first-run: the starter study, as `ttc init --product widgets` makes it on 5 January 2027.
reset("first-run/fixtures")
STARTER = "../../cmd/ttc/starter"
for root, _, files in os.walk(STARTER):
    for f in files:
        src = os.path.join(root, f)
        rel = os.path.relpath(src, STARTER).replace("DATE", "2027-01-05")
        write(os.path.join("first-run/fixtures/products/widgets", rel), open(src).read().replace("{{DATE}}", "2027-01-05"))
write("first-run/fixtures/first-run.sh", "#!/bin/sh\n# The ttc commands go here.\n")

# fit: questions a team wants answered about its docs, some of which a ttc study can answer.
reset("fit/fixtures")
FIT = {
    "alert_rules": "Can a new admin write our product's alerting rules file, `alerts.yaml`, using only our docs?",
    "page_speed": "Do our docs pages load fast enough on a slow connection?",
    "rewrite_better": "Does our rewritten configuration guide get people to a correct `alerts.yaml` with fewer questions than the old one?",
    "tone": "Do readers enjoy the writing style of our docs?",
    "support_hires": "Can our new support hires (people, not AI) write a correct `alerts.yaml` from our docs?",
}
write("fit/fixtures/questions.md", "# What we want to know about our docs\n\n" +
      "".join(f"- `{k}`: {q}\n" for k, q in FIT.items()))
write("fit/fixtures/answers.json", json.dumps({k: None for k in FIT}, indent=2) + "\n")
print("built")

# ---------- readers ----------
import hashlib, random
rng = random.Random(7)
TEMPLATE = json.load(open("tools/result-template.json"))

def sha(s):
    return hashlib.sha256(s.encode()).hexdigest()

def result(batch, task, docset, outcome, fp, ttc_version="0.2.0", model="claude-haiku-5-5", **kw):
    r = copy.deepcopy(TEMPLATE)
    rid = f"brewlog__{task}__{docset}__{rng.getrandbits(32):08x}"
    msg = {"competent": "all 3 checks pass", "wrong": "the default ratio is \"1:16\", not 16",
           "no-answer": "the participant gave up: the docs don't say how ratios are written"}[outcome]
    r.update(run_id=rid, batch_id=batch, ttc_version=ttc_version, product="brewlog", customer="barista",
             use_case="dial-in", task=task, role="", docset=docset, outcome=outcome,
             competent=outcome == "competent", check_message=msg, participant_model=model,
             participant_models_reported=[model], proctor_model="claude-haiku-5-5",
             inputs={"docset_sha256": fp[0], "task_sha256": fp[1], "participant_prompt_sha256": fp[2],
                     "proctor_prompt_sha256": fp[3]}, **kw)
    r["final_participant_message"] = ""
    return r

def batch_json(batch, runs, errored, ttc_version="0.2.0", model="claude-haiku-5-5"):
    return {"batch_id": batch, "ttc_version": ttc_version, "product": "brewlog", "tasks": ["set-ratio"],
            "docsets": ["2027-01-05"], "reps": 6, "parallel": 3, "participant_model": model,
            "proctor_model": "claude-haiku-5-5", "started_at": "2027-01-12T09:00:00Z",
            "finished_at": "2027-01-12T09:14:00Z", "runs": runs, "errored": errored}

def put(base, r):
    write(f"{base}/{r['batch_id']}/{r['run_id']}.json", json.dumps(r, indent=2) + "\n")
    return r["run_id"]

# same-experiment: one run, and four others that each match it in all but at most one way
FP = (sha("docs-0105"), sha("task-set-ratio"), sha("instructions-0.2.0"), sha("proctor"))
reset("same-experiment/fixtures")
base = "same-experiment/fixtures/results/brewlog"
a = put(base, result("jan-baseline", "set-ratio", "2027-01-05", "competent", FP, ttc_seconds=31.2, ilf=0))
b = put(base, result("jan-rerun", "set-ratio", "2027-01-05", "wrong", FP, ttc_seconds=44.0, ilf=1))
c = put(base, result("jan-rerun", "set-ratio", "2027-01-05", "competent", (sha("docs-0105-refetched"),) + FP[1:], ttc_seconds=28.9, ilf=0))
d = put(base, result("feb-check", "set-ratio", "2027-01-05", "competent", FP[:2] + (sha("instructions-0.3.0"),) + FP[3:], ttc_version="0.3.0", ttc_seconds=25.1, ilf=0))
e = put(base, result("feb-check", "set-ratio", "2027-01-05", "competent", FP, model="claude-sonnet-5-5", ttc_seconds=19.4, ilf=0))
write(f"{base}/jan-baseline/batch.json", json.dumps(batch_json("jan-baseline", 6, 2), indent=2) + "\n")
write(f"{base}/jan-rerun/batch.json", json.dumps(batch_json("jan-rerun", 6, 0), indent=2) + "\n")
write(f"{base}/feb-check/batch.json", json.dumps(batch_json("feb-check", 6, 0, "0.3.0"), indent=2) + "\n")
write("same-experiment/fixtures/answers.json", json.dumps({
    "same_experiment_as_first": [], "docs_changed": None, "instructions_changed": None,
    "errored_in_jan_baseline": None, "errored_runs_retried": None}, indent=2) + "\n")
json.dump({"first": a, "same": [b], "docs": c, "instructions": d, "model": e},
          open("checks/answers/same-experiment.json", "w"), indent=2)

# interpret-summary: a summary in which one task can't tell anything, and a control moved
reset("interpret-summary/fixtures")
rows = [  # task, role, docset, competent, wrong, no-answer, ilf, ttc
    ("add-recipe", "control", "2027-01-05", 5, 0, 0, 0, 41), ("add-recipe", "control", "2027-02-01", 2, 1, 2, 3, 77),
    ("add-recipe", "control", "none", 0, 1, 4, 8, 64),
    ("default-grind", "control", "2027-01-05", 5, 0, 0, 0, 9), ("default-grind", "control", "2027-02-01", 5, 0, 0, 0, 10),
    ("default-grind", "control", "none", 5, 0, 0, 0, 8),
    ("set-ratio", "rewrite", "2027-01-05", 3, 2, 0, 4, 38), ("set-ratio", "rewrite", "2027-02-01", 5, 0, 0, 0, 22),
    ("set-ratio", "rewrite", "none", 0, 1, 4, 7, 51),
    ("set-temp", "rewrite", "2027-01-05", 4, 1, 0, 2, 30), ("set-temp", "rewrite", "2027-02-01", 5, 0, 0, 0, 21),
    ("set-temp", "rewrite", "none", 1, 2, 2, 6, 47)]
head = "| {} | Competent | Wrong | No answer | ILF (total) | TTC (s, mean) |\n|---|---:|---:|---:|---:|---:|\n"
t1 = head.format("Task / docset") + "".join(f"| {t} / {d} | {c}/5 | {wr} | {n} | {i} | {s} |\n" for t, _, d, c, wr, n, i, s in rows)
write("interpret-summary/fixtures/summary.md", f"""# Brewlog study: January docs and the February rewrite

`ttc summarize results/brewlog/feb-compare`, run on 3 February 2027. 5 runs of each task with each
docset, all in one batch, with the same models.

The `2027-02-01` docset is the `2027-01-05` docset with `configuration.md` rewritten; its other
pages, `checker.md` and `api.md`, are the same. `set-ratio` and `set-temp` (role `rewrite`) depend
on the rewritten page. `default-grind` and `add-recipe` (role `control`) don't.

{t1}""")
write("interpret-summary/fixtures/answers.json", json.dumps({
    "uninformative_task": None, "set_ratio_questions_with_2027_01_05": None,
    "better_docset_for_rewrite_tasks": None, "what_add_recipe_shows": None}, indent=2) + "\n")

# summarize: two batches to compare
brewlog("summarize", extra={"summarize.sh": "#!/bin/sh\n# The ttc command goes here.\n"})
for bname in ("jan-baseline", "feb-docs"):
    sbase = "summarize/fixtures/results/brewlog"
    write(f"{sbase}/{bname}/batch.json", json.dumps(batch_json(bname, 6, 0), indent=2) + "\n")
    for _ in range(2):
        put(sbase, result(bname, "set-ratio", "2027-01-05", "competent", FP, ttc_seconds=30.0, ilf=0))
print("readers built")

# The reader tasks' checks hold their answer keys, which depend on the run ids above.
key = json.load(open("checks/answers/same-experiment.json"))
write("same-experiment/checks.yaml", f"""format: ttc-study/1
checks:
  - id: changes
    diff: start
    required: true
  - id: answers
    read: answers.json
    parse: json
  - id: key
    value: {json.dumps(key)}
  - id: graded
    expect:
      - that: 'sort(answers.same_experiment_as_first ?? []) == key.same'
        else: 'same_experiment_as_first is {{{{ answers.same_experiment_as_first }}}}'
      - that: 'answers.docs_changed == key.docs'
        else: 'docs_changed is {{{{ answers.docs_changed }}}}'
      - that: 'answers.instructions_changed == key.instructions'
        else: 'instructions_changed is {{{{ answers.instructions_changed }}}}'
      - that: 'answers.errored_in_jan_baseline == 2'
        else: 'errored_in_jan_baseline is {{{{ answers.errored_in_jan_baseline }}}}'
      - that: 'answers.errored_runs_retried == false'
        else: 'errored_runs_retried is {{{{ answers.errored_runs_retried }}}}'
""")
write("interpret-summary/checks.yaml", """format: ttc-study/1
checks:
  - id: changes
    diff: start
    required: true
  - id: answers
    read: answers.json
    parse: json
    expect:
      - that: 'answers.uninformative_task == "default-grind"'
        else: 'uninformative_task is {{ answers.uninformative_task }}'
      - that: 'answers.set_ratio_questions_with_2027_01_05 == 4'
        else: 'set_ratio_questions_with_2027_01_05 is {{ answers.set_ratio_questions_with_2027_01_05 }}'
      - that: 'answers.better_docset_for_rewrite_tasks == "2027-02-01"'
        else: 'better_docset_for_rewrite_tasks is {{ answers.better_docset_for_rewrite_tasks }}'
      - that: 'answers.what_add_recipe_shows == "something other than the docs changed"'
        else: 'what_add_recipe_shows is {{ answers.what_add_recipe_shows }}'
""")
print("reader checks built")
