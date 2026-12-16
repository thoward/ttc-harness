#!/usr/bin/env python3
"""Run a single TTC/ILF study: one product, one task, one docs condition.

Reader sandbox: the reader runs with its working directory set to a fresh temp directory outside
this repo, holding a copy of the condition's docs, task.md, and the task's workspace/ files (if
any) -- nothing else. It runs via `claude -p` with only the Read, Grep, Glob and Write tools, no MCP
servers and no user settings. Read-only tools are allowed only inside its working directory, so it
can't reach this repo's answer keys. That's the whole sandbox: no internet, no product source, docs
only.

Proctor: see proctor.py. Unrestricted, answers as a real expert, never sees the task's answer key.

Metrics: wall-clock time (measured here), reader turns, tool calls ("steps") and token usage (read
directly from the `claude -p --output-format stream-json` events -- real reported numbers, not
estimates), how much of the docs the reader actually pulled into context (characters returned by
its Read/Grep/Glob calls), and ILF = number of proctor round-trips. Every tool call, and every
question and answer, is saved in the result's `transcript`.

Docs conditions: `full` (the product's docs/full/), `none` (an empty docs/ directory: what does the
reader already know?), or any other name -- a product-level condition in
products/<product>/docs/<condition>/ (see ablate.py --condition) if one exists, else the task's
own docs/<condition>/.

Usage:
    python3 run_study.py --product tailscale-grants --task restrict-via-relay --condition full
    python3 run_study.py --product tailscale-grants --task restrict-via-relay --condition degraded
    python3 run_study.py --product tailscale-policy --task node-sharing-receive --condition regressed
"""
import argparse
import json
import re
import shutil
import subprocess
import sys
import tempfile
import time
import uuid
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from proctor import ask_expert, GENERIC_FALLBACK_PROMPT

REPO_ROOT = Path(__file__).parent.parent
MAX_HELP_ROUNDS = 5
READER_MODEL = "haiku"
READER_TOOLS = "Read,Grep,Glob,Write"
DOCS_TOOLS = {"Read", "Grep", "Glob"}
CALL_TIMEOUT_S = 600

READER_SYSTEM_PROMPT = """You are completing a documentation task. Read task.md in your working
directory for what the task actually asks -- this prompt only covers the harness mechanics, which
are the same for every task:

- Tools: you have Read, Grep, and Glob to explore the docs/ directory, and Write to save your
  answer. You do not have Bash, web search, or any other tools.
- Source of truth: the docs/ directory is your ONLY source of truth. Do not rely on any prior or
  general knowledge you may have of the product being documented -- if it's not in docs/, treat it
  as unknown.
- Output: when you have a final answer, write it to a file named `answer.json` in your working
  directory -- just the raw content task.md asks for, no explanation, no markdown fences.
- Asking for help: if you cannot determine something from the docs, do not guess. Instead, write
  your question to a file named `question.txt` and stop (end your turn without writing
  answer.json). You'll be given an answer and asked to continue."""


def run_claude(prompt: str, cwd: Path, system_prompt: str, resume: str | None = None) -> dict:
    """One reader call. Returns the final result event, plus `steps`: every tool call it made, with
    how many characters each returned, and anything it said along the way."""
    cmd = ["claude", "-p", prompt, "--model", READER_MODEL,
           "--tools", READER_TOOLS,
           # Read-only tools are allowed inside the sandbox by default and denied outside it;
           # only Write needs allowing.
           "--allowedTools", "Write",
           "--strict-mcp-config", "--setting-sources", "",
           "--output-format", "stream-json", "--verbose"]
    if resume:
        cmd += ["--resume", resume]
    else:
        cmd += ["--system-prompt", system_prompt]
    result = subprocess.run(cmd, cwd=str(cwd), capture_output=True, text=True, timeout=CALL_TIMEOUT_S)
    final, steps, pending = None, [], {}
    for line in result.stdout.splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if event.get("type") == "result":
            final = event
        message = event.get("message")
        content = message.get("content") if isinstance(message, dict) else None
        if not isinstance(content, list):
            continue
        for block in content:
            if block.get("type") == "tool_use":
                step = {"tool": block["name"], "input": block.get("input", {}), "result_chars": 0}
                pending[block["id"]] = step
                steps.append(step)
            elif block.get("type") == "tool_result" and block.get("tool_use_id") in pending:
                body = block.get("content")
                if isinstance(body, list):
                    body = "".join(b.get("text", "") for b in body if isinstance(b, dict))
                pending[block["tool_use_id"]]["result_chars"] = len(body or "")
                pending[block["tool_use_id"]]["error"] = bool(block.get("is_error"))
            elif block.get("type") == "text" and event.get("type") == "assistant" and block.get("text", "").strip():
                steps.append({"said": block["text"].strip()})
    if final is None:
        raise RuntimeError(f"claude -p failed: {result.stderr[:500] or result.stdout[-500:]}")
    final["steps"] = steps
    return final


def reads_docs(step: dict) -> bool:
    """Did this tool call pull documentation into the reader's context? Reads count only under
    docs/ (not task.md or the task's own files); searches count when they search docs/."""
    if step["tool"] not in DOCS_TOOLS:
        return False
    target = step["input"].get("file_path") or step["input"].get("path") or ""
    if step["tool"] == "Read":
        return "/docs/" in target or target.startswith("docs/")
    return "docs" in target or "docs/" in step["input"].get("pattern", "") or not target


def doc_tokens(usage: dict) -> int:
    u = usage.get("usage", usage)
    return (u.get("input_tokens", 0)
            + u.get("cache_creation_input_tokens", 0)
            + u.get("cache_read_input_tokens", 0))


def run_study(product: str, task: str, condition: str, out_dir: Path | None = None) -> dict:
    product_dir = REPO_ROOT / "products" / product
    task_dir = product_dir / "tasks" / task

    # "full" is shared, real synced docs at the product level. "none" is no docs at all. Any other
    # condition is product-level if the product declares it (ablate.py --condition: one docs
    # version shared by every task, so some tasks can serve as controls), else task-specific (see
    # ablate.py's docstring: different tasks ablate different things from the same full/ docs).
    if condition == "none":
        docs_src = None
    elif condition == "full" or (product_dir / "docs" / condition).exists():
        docs_src = product_dir / "docs" / condition
    else:
        docs_src = task_dir / "docs" / condition

    if docs_src is not None and not docs_src.exists():
        raise SystemExit(f"no docs condition '{condition}' at {docs_src}")

    run_id = f"{product}__{task}__{condition}__{uuid.uuid4().hex[:8]}"
    # Outside the repo, so the reader can't wander into answer keys (see run_claude).
    sandbox = Path(tempfile.mkdtemp(prefix=f"ttc-{run_id}-")).resolve()
    docs_dest = sandbox / "docs"
    if docs_src is None:
        docs_dest.mkdir()
    else:
        shutil.copytree(docs_src, docs_dest, ignore=shutil.ignore_patterns("MIRRORED.txt"))
    # Strip HTML comments (e.g. sync_docs.py provenance notes) before the reader ever sees these
    # files -- the reader must never see anything about how/why a doc file was produced.
    for doc_file in docs_dest.rglob("*"):
        if doc_file.is_file():
            cleaned = re.sub(r"<!--.*?-->\n*", "", doc_file.read_text(), flags=re.DOTALL)
            doc_file.write_text(cleaned)
    shutil.copy(task_dir / "task.md", sandbox / "task.md")
    if (task_dir / "workspace").is_dir():  # files the task starts from, e.g. a policy to change
        shutil.copytree(task_dir / "workspace", sandbox, dirs_exist_ok=True)

    proctor_prompt_path = task_dir / "proctor_prompt.md"
    if proctor_prompt_path.exists():
        proctor_system_prompt = proctor_prompt_path.read_text()
    else:
        print(f"[{run_id}] WARNING: no proctor_prompt.md for task '{task}', using generic fallback")
        proctor_system_prompt = GENERIC_FALLBACK_PROMPT

    print(f"[{run_id}] starting reader (condition={condition})...")
    t0 = time.monotonic()

    ilf = 0
    reader_calls = []
    qa_log = []
    transcript = []
    proctor_cost = 0.0
    session_id = None
    prompt = "Begin. Read task.md and follow its instructions."

    for round_num in range(MAX_HELP_ROUNDS + 1):
        resp = run_claude(prompt, cwd=sandbox, system_prompt=READER_SYSTEM_PROMPT, resume=session_id)
        reader_calls.append(resp)
        transcript.extend(resp["steps"])
        session_id = resp.get("session_id", session_id)

        question_file = sandbox / "question.txt"
        answer_file = sandbox / "answer.json"

        if answer_file.exists():
            break
        if question_file.exists():
            question = question_file.read_text().strip()
            question_file.unlink()
            if round_num < MAX_HELP_ROUNDS:
                print(f"[{run_id}] reader asked: {question[:120]}")
                expert = ask_expert(question, system_prompt=proctor_system_prompt)
                ilf += 1
                proctor_cost += expert["cost_usd"]
                qa_log.append({"question": question, "answer": expert["answer"]})
                transcript.append({"asked": question, "expert": expert["answer"]})
                prompt = f"The expert says: {expert['answer']}\n\nContinue your task."
                continue
            # Ran out of help rounds with a question still pending: it's still a real
            # help-seeking act (still counts as ILF), just one we never got to answer.
            ilf += 1
            qa_log.append({"question": question, "answer": None,
                           "note": "ran out of help rounds (MAX_HELP_ROUNDS), not answered"})
            transcript.append({"asked": question, "expert": None})
        break

    elapsed_s = time.monotonic() - t0
    total_turns = sum(r.get("num_turns", 0) for r in reader_calls)
    total_doc_tokens = sum(doc_tokens(r) for r in reader_calls)
    tool_steps = [st for st in transcript if "tool" in st]
    docs_chars_read = sum(st["result_chars"] for st in tool_steps if reads_docs(st))
    reader_cost = sum(r.get("total_cost_usd", 0) for r in reader_calls)
    total_cost = reader_cost + proctor_cost

    answer_file = sandbox / "answer.json"
    check_script = task_dir / "check.py"
    if answer_file.exists():
        check = subprocess.run(
            [sys.executable, str(check_script), str(answer_file)],
            capture_output=True, text=True,
        )
        passed = check.returncode == 0
        check_output = check.stdout.strip()
        answer_text = answer_file.read_text()
    else:
        passed = False
        check_output = "FAIL: reader never produced answer.json"
        answer_text = None

    final_message = reader_calls[-1].get("result") if reader_calls else None

    result = {
        "run_id": run_id,
        "product": product,
        "task": task,
        "condition": condition,
        "model": READER_MODEL,
        "passed": passed,
        "check_output": check_output,
        "answer": answer_text,
        "qa_log": qa_log,
        "final_reader_message": final_message,
        "ttc_seconds": round(elapsed_s, 2),
        "ilf": ilf,
        "steps": len(tool_steps),
        "docs_chars_read": docs_chars_read,
        "reader_turns": total_turns,
        "doc_tokens": total_doc_tokens,
        "cost_usd": round(total_cost, 5),
        "reader_cost_usd": round(reader_cost, 5),
        "proctor_cost_usd": round(proctor_cost, 5),
        "reader_rounds": len(reader_calls),
        "transcript": transcript,
    }

    results_dir = out_dir or REPO_ROOT / "results"
    results_dir.mkdir(parents=True, exist_ok=True)
    out_path = results_dir / f"{run_id}.json"
    out_path.write_text(json.dumps(result, indent=2))
    print(f"[{run_id}] {check_output}")
    print(f"[{run_id}] TTC={result['ttc_seconds']}s  ILF={ilf}  steps={len(tool_steps)}  "
          f"docs_chars_read={docs_chars_read}  cost=${result['cost_usd']}")
    print(f"[{run_id}] -> {out_path}")
    return result


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--task", required=True)
    ap.add_argument("--condition", required=True)
    ap.add_argument("--out-dir", type=Path, help="where to write the result (default: results/)")
    args = ap.parse_args()
    run_study(args.product, args.task, args.condition, args.out_dir)
