#!/usr/bin/env python3
"""Check the ttc commands in a script the participant wrote, without running them.

    commands.py <spec.json>

The spec, relative to this file's directory:
  {"file": "run.sh",                      the script, in the participant's working directory
   "commands": [{"sub": "run", "flags": {...}, "args": [...]}, ...],   each must be in the script
                                          ("under": "dir" instead of args: every argument is dir or in it)
   "only": true,                          no other ttc commands but show, version and help (default true)
   "forbid": ["Dana"],                    text that mustn't appear in the script, outside its comments
   "require": ["regex", ...]}             regexes the script must match

Shell variables the script sets (NAME=value, export NAME=value) are expanded first, so a URL or flag
built from them counts as written out. A value worked out as the script runs ($(...)) stays a variable.

A flag's expected value is a string (exact), a list (a comma-separated list with these items, in
any order), {"one_of": [...]}, or null (the flag must be absent). Flags the command doesn't have are
always wrong. Prints JSON: {"ok": bool, "problems": [...]}.
"""
import json, os, re, shlex, sys

FLAGS = {  # every flag of every ttc command, as `ttc <command> -h` lists them
    "init": {"product", "root"},
    "mirror": {"product", "name", "sitemap", "pause", "max-pages", "root"},
    "show": {"product", "root"},
    "check": {"product", "task", "message", "root"},
    "run": {"product", "task", "docset", "reps", "parallel", "out", "batch", "root", "participant-model",
            "proctor-model", "proctor", "participant", "participant-id", "workdir"},
    "summarize": {"runs"},
    "version": set(), "help": set(),
}

def parse(words):
    sub, flags, args, problems = (words[0] if words else ""), {}, [], []
    i = 1
    while i < len(words):
        a = words[i]
        if a.startswith("-") and len(a) > 1:
            name = a.lstrip("-")
            if "=" in name:
                name, val = name.split("=", 1)
            elif i + 1 < len(words) and not words[i + 1].startswith("-"):
                val = words[i + 1]; i += 1
            else:
                val = ""
            if name not in FLAGS.get(sub, set()):
                problems.append(f"`ttc {sub}` has no --{name} flag")
            flags[name] = val
        else:
            args.append(a.rstrip("/") if len(a) > 1 else a)
        i += 1
    if sub not in FLAGS:
        problems.append(f"ttc has no {sub!r} command")
    return sub, flags, args, problems

def matches(want, got):
    if want is None:
        return got is None
    if got is None:
        return False
    if isinstance(want, list):
        return sorted(x for x in got.split(",") if x) == sorted(want)
    if isinstance(want, dict):
        return got in want["one_of"]
    return got == want or (want.startswith("/") and got.rstrip("/") == want)

def split(line):
    """Shell words, with ; && || | ( ) as words of their own even when attached."""
    lex = shlex.shlex(line, posix=True, punctuation_chars=";&|()")
    lex.whitespace_split = True
    lex.commenters = "#"
    return list(lex)

def expand(text):
    """Expand the variables the script sets: $NAME, ${NAME} and ${NAME:-default}."""
    env = {}
    def sub(s):
        s = re.sub(r"\$\{(\w+):?-([^}]*)\}", lambda m: env.get(m.group(1)) or m.group(2), s)
        return re.sub(r"\$\{(\w+)\}|\$(\w+)", lambda m: env.get(m.group(1) or m.group(2), m.group(0)), s)
    out = []
    for line in text.splitlines():
        line = sub(line)
        m = re.match(r"\s*(?:export\s+)?(\w+)=(.*)$", line)
        if m and ("$(" in m.group(2) or "`" in m.group(2)):
            env.pop(m.group(1), None)  # worked out when the script runs: it stays a variable
        elif m:
            try:
                env[m.group(1)] = " ".join(shlex.split(m.group(2), comments=True))
            except ValueError:
                pass
        out.append(line)
    return "\n".join(out) + "\n"

def uncommented(text):
    words = []
    for line in text.splitlines():
        try:
            words += shlex.split(line, comments=True)
        except ValueError:
            words.append(line)
    return " ".join(words)

def main():
    spec = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), sys.argv[1])))
    work = os.environ.get("TTC_WORKDIR", ".")
    problems = []
    try:
        text = open(os.path.join(work, spec["file"])).read()
    except OSError:
        print(json.dumps({"ok": False, "problems": [f"{spec['file']} doesn't exist"]})); return
    text = expand(text)
    code = uncommented(text)
    for f in spec.get("forbid", []):
        if f.lower() in code.lower():
            problems.append(f"{spec['file']} mentions {f!r}")
    for r in spec.get("require", []):
        if not re.search(r, text):
            problems.append(f"{spec['file']} doesn't match {r!r}")
    cmds = []
    for line in text.replace("\\\n", " ").splitlines():
        try:
            words = split(line)
        except ValueError:
            continue
        for j, w in enumerate(words):
            # a ttc command anywhere: `ttc <subcommand>`, also after if, !, sudo, &&, or inside $(...)
            if os.path.basename(w.lstrip("$(`")) in ("ttc", "ttc.exe") and j + 1 < len(words) and words[j + 1] in FLAGS:
                end = next((k for k in range(j + 1, len(words)) if words[k] in ("&&", ";", "||", "|", ")") or words[k].endswith(("`", ")"))), len(words))
                cmds.append(parse(words[j + 1:end]))
    for sub, flags, args, probs in cmds:
        problems += probs
    found = []
    for want in spec["commands"]:
        best = None
        for n, (sub, flags, args, _) in enumerate(cmds):
            if sub != want["sub"]:
                continue
            miss = [f"--{k} is {flags.get(k)!r}" if k in flags else f"--{k} is missing"
                    for k, v in want.get("flags", {}).items() if not matches(v, flags.get(k))]
            under = want.get("under")  # each argument is this directory, or inside it
            miss += [f"the argument {a!r} is missing" for a in want.get("args", []) if a.rstrip("/") not in args]
            if under:
                miss += [f"the argument {a!r} isn't in {under}" for a in args if a != under and not a.startswith(under + "/")]
                if not args:
                    miss.append(f"there's no argument in {under}")
            if best is None or len(miss) < len(best[1]):
                best = (n, miss)
        if best is None:
            problems.append(f"there's no `ttc {want['sub']}` command")
        elif best[1]:
            problems.append(f"`ttc {want['sub']}`: " + "; ".join(best[1]))
        else:
            found.append(best[0])
    useful = [c for c in cmds if c[0] not in ("show", "version", "help")]
    if spec.get("only", True) and len(useful) > len(spec["commands"]):
        problems.append(f"{spec['file']} has {len(useful)} ttc commands; it should have {len(spec['commands'])}")
    print(json.dumps({"ok": not problems, "problems": problems}))

main()
