#!/usr/bin/env python3
"""Run a single TTC/ILF study: one product, one task, one docs condition.

Reader sandbox: the reader runs with its working directory set to a scratch copy of the condition's
docs (and nothing else), via `claude -p` restricted to --allowedTools "Read,Grep,Glob,Write" -- no
Bash, no WebSearch/WebFetch, no source access. That's the whole sandbox: no internet, no product
source, docs only.

Proctor: see proctor.py. Unrestricted, answers as a real expert, never sees the task's answer key.

Metrics: wall-clock time (measured here), reader turns and token usage (read directly from the
`claude -p --output-format json` response -- these are real reported numbers, not estimated), and
ILF = number of proctor round-trips.

Usage:
    python3 run_study.py --product tailscale-grants --task restrict-via-relay --condition full
    python3 run_study.py --product tailscale-grants --task restrict-via-relay --condition degraded
"""
import argparse
import json
import re
import shutil
import subprocess
import sys
import time
import uuid
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from proctor import ask_expert, GENERIC_FALLBACK_PROMPT

REPO_ROOT = Path(__file__).parent.parent
MAX_HELP_ROUNDS = 5
READER_MODEL = "haiku"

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


def run_claude(prompt: str, cwd: Path, allowed_tools: str, system_prompt: str,
               resume: str | None = None) -> dict:
    cmd = ["claude", "-p", prompt, "--model", READER_MODEL,
           "--allowedTools", allowed_tools, "--output-format", "json"]
    if resume:
        cmd += ["--resume", resume]
    else:
        cmd += ["--system-prompt", system_prompt]
    result = subprocess.run(cmd, cwd=str(cwd), capture_output=True, text=True, timeout=180)
    if result.returncode != 0 and not result.stdout.strip():
        raise RuntimeError(f"claude -p failed: {result.stderr[:500]}")
    return json.loads(result.stdout)


def doc_tokens(usage: dict) -> int:
    u = usage.get("usage", usage)
    return (u.get("input_tokens", 0)
            + u.get("cache_creation_input_tokens", 0)
            + u.get("cache_read_input_tokens", 0))


def run_study(product: str, task: str, condition: str) -> dict:
    product_dir = REPO_ROOT / "products" / product
    task_dir = product_dir / "tasks" / task

    # "full" is shared, real synced docs at the product level. Any other condition (e.g.
    # "degraded") is task-specific -- see ablate.py's docstring for why: different tasks ablate
    # different things from the same full/ docs, so ablated conditions live under the task.
    if condition == "full":
        docs_src = product_dir / "docs" / "full"
    else:
        docs_src = task_dir / "docs" / condition

    if not docs_src.exists():
        raise SystemExit(f"no docs condition '{condition}' at {docs_src}")

    run_id = f"{product}__{task}__{condition}__{uuid.uuid4().hex[:8]}"
    sandbox = REPO_ROOT / ".runs" / run_id
    sandbox.mkdir(parents=True)
    docs_dest = sandbox / "docs"
    shutil.copytree(docs_src, docs_dest)
    # Strip HTML comments (e.g. sync_docs.py provenance notes) before the reader ever sees these
    # files -- the reader must never see anything about how/why a doc file was produced.
    for doc_file in docs_dest.rglob("*"):
        if doc_file.is_file():
            cleaned = re.sub(r"<!--.*?-->\n*", "", doc_file.read_text(), flags=re.DOTALL)
            doc_file.write_text(cleaned)
    shutil.copy(task_dir / "task.md", sandbox / "task.md")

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
    proctor_cost = 0.0
    session_id = None
    prompt = "Begin. Read task.md and follow its instructions."

    for round_num in range(MAX_HELP_ROUNDS + 1):
        resp = run_claude(
            prompt, cwd=sandbox, allowed_tools="Read,Grep,Glob,Write",
            system_prompt=READER_SYSTEM_PROMPT, resume=session_id,
        )
        reader_calls.append(resp)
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
                prompt = f"The expert says: {expert['answer']}\n\nContinue your task."
                continue
            # Ran out of help rounds with a question still pending: it's still a real
            # help-seeking act (still counts as ILF), just one we never got to answer.
            ilf += 1
            qa_log.append({"question": question, "answer": None,
                           "note": "ran out of help rounds (MAX_HELP_ROUNDS), not answered"})
        break

    elapsed_s = time.monotonic() - t0
    total_turns = sum(r.get("num_turns", 0) for r in reader_calls)
    total_doc_tokens = sum(doc_tokens(r) for r in reader_calls)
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
        "reader_turns": total_turns,
        "doc_tokens": total_doc_tokens,
        "cost_usd": round(total_cost, 5),
        "reader_cost_usd": round(reader_cost, 5),
        "proctor_cost_usd": round(proctor_cost, 5),
        "reader_rounds": len(reader_calls),
    }

    results_dir = REPO_ROOT / "results"
    results_dir.mkdir(exist_ok=True)
    out_path = results_dir / f"{run_id}.json"
    out_path.write_text(json.dumps(result, indent=2))
    print(f"[{run_id}] {check_output}")
    print(f"[{run_id}] TTC={result['ttc_seconds']}s  ILF={ilf}  turns={total_turns}  "
          f"doc_tokens={total_doc_tokens}  cost=${result['cost_usd']}")
    print(f"[{run_id}] -> {out_path}")
    return result


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--product", required=True)
    ap.add_argument("--task", required=True)
    ap.add_argument("--condition", required=True)
    args = ap.parse_args()
    run_study(args.product, args.task, args.condition)
