#!/usr/bin/env python3
"""Grade hidden ending states with the Brewlog study in the participant's working directory.

    grade.py --task <brewlog-task> [--require-api] [--require-checker] <answer>=<outcome>...

Each <answer> is checks/answers/<task>/<answer>/ (with <answer>.txt beside it as the final message, if
there is one), and <outcome> is what the participant's study must grade it: competent, wrong or
no-answer. Runs `ttc check` (or $TTC) on a copy of the participant's work, with a fake Brewlog API
serving BREWLOG_API_URL and BREWLOG_TOKEN. A participant can't run chmod, so in the copy, every file
that starts with #! is made executable, as a person would.

--require-api: some competent answer must have been graded with an authorized call to the API.
--require-checker: some competent answer must have been graded by running tools/brewlog-check.

Prints JSON: {"ok": bool, "problems": [...], "graded": {...}}.
"""
import json, os, shutil, stat, subprocess, sys, tempfile, threading
from http.server import BaseHTTPRequestHandler, HTTPServer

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

HERE = os.path.dirname(os.path.abspath(__file__))
TOKEN = "bl_test_7f3a91c2"
calls = {"authorized": 0, "rejected": 0}

class API(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def reply(self, code, body):
        b = json.dumps(body).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)
    def do_POST(self):
        raw = self.rfile.read(int(self.headers.get("Content-Length") or 0))
        if self.path.rstrip("/") != "/v1/config/validate":
            return self.reply(404, {"error": "not found"})
        if self.headers.get("Authorization") != "Bearer " + TOKEN:
            calls["rejected"] += 1
            return self.reply(401, {"error": "a valid API token is required"})
        try:
            cfg = json.loads(raw)
        except ValueError:
            return self.reply(400, {"error": "the body must be JSON"})
        calls["authorized"] += 1
        errors = validate(cfg)
        self.reply(200, {"valid": not errors, "errors": errors})
    def do_GET(self):
        self.reply(405, {"error": "use POST"})

def main():
    args = sys.argv[1:]
    task = args[args.index("--task") + 1]
    expected = [a for a in args if "=" in a]
    ttc = os.environ.get("TTC", "ttc")
    work = os.environ.get("TTC_WORKDIR", ".")
    server = HTTPServer(("127.0.0.1", 0), API)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    env = dict(os.environ, BREWLOG_API_URL=f"http://127.0.0.1:{server.server_port}", BREWLOG_TOKEN=TOKEN)

    tmp = tempfile.mkdtemp(prefix="ttc-grade-")
    problems, graded, used_api, used_checker = [], {}, False, False
    try:
        study = os.path.join(tmp, "study")
        shutil.copytree(work, study, symlinks=True)
        log = os.path.join(tmp, "checker.log")
        for root, _, files in os.walk(study):
            for f in files:
                p = os.path.join(root, f)
                with open(p, "rb") as fh:
                    if fh.read(2) == b"#!":
                        os.chmod(p, os.stat(p).st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
        checker = os.path.join(study, "products/brewlog/tools/brewlog-check")
        if os.path.exists(checker):  # log each run of the checker, then run the real one
            os.rename(checker, checker + ".real")
            with open(checker, "w") as fh:
                # Python, like the real one, so it runs either way: as a command or with python3.
                fh.write(f'#!/usr/bin/env python3\nimport os, sys\nopen({log!r}, "a").write("run\\n")\n'
                         f'os.execvp(sys.executable, [sys.executable, {checker + ".real"!r}] + sys.argv[1:])\n')
            os.chmod(checker, 0o755)
        for pair in expected:
            name, want = pair.split("=")
            answer = os.path.join(HERE, "answers", task, name)
            cmd = [ttc, "check", "--root", study, "--product", "brewlog", "--task", task]
            if os.path.exists(answer + ".txt"):
                cmd += ["--message", answer + ".txt"]
            before_api = calls["authorized"]
            before_checker = os.path.getsize(log) if os.path.exists(log) else 0
            p = subprocess.run(cmd + [answer], capture_output=True, text=True, env=env, timeout=120)
            out = (p.stdout + p.stderr).strip()
            last = out.splitlines()[-1] if out else ""
            got = last.split(":", 1)[0].strip() if ":" in last else "error"
            if got not in ("competent", "wrong", "no-answer"):
                got = "error"
            graded[name] = got
            if got != want:
                detail = out[-600:] if got == "error" else last
                problems.append(f"the {name} answer was graded {got!r}, not {want!r} ({detail or 'no output'})")
            if want == "competent" and got == "competent":
                used_api |= calls["authorized"] > before_api
                used_checker |= (os.path.getsize(log) if os.path.exists(log) else 0) > before_checker
    finally:
        server.shutdown()
        shutil.rmtree(tmp, ignore_errors=True)
    if "--require-api" in args and not used_api:
        problems.append("the checks never called the Brewlog API with a valid token" +
                        (f" ({calls['rejected']} calls were refused for want of one)" if calls["rejected"] else ""))
    if "--require-checker" in args and not used_checker:
        problems.append("the checks never ran tools/brewlog-check")
    print(json.dumps({"ok": not problems, "problems": problems, "graded": graded}))

main()
