"""The proctor: an unrestricted expert the reader can ask questions of.

Per the corrected methodology (see the blog post this harness accompanies): the proctor is NOT a
second, stricter copy of the docs. It's a stand-in for the real expert a user would actually reach
out to -- an engineer, a peer, a support person -- with its own knowledge, the open internet, and
(where applicable) read access to source. It is explicitly NOT shown the task's answer key or
check.py, so it can't "cheat" by reading the oracle.

Every question routed through here counts as one ILF (Independent Learning Factor) event, counted
by the caller in run_study.py -- this module just answers.
"""
import json
import subprocess

PROCTOR_SYSTEM_PROMPT = """You are answering a question from a colleague who is trying to write a
Tailscale access-control policy. Answer as a real subject-matter expert would: use your own
knowledge, and use web search/fetch if you need to check current documentation or source. Give a
direct, concise answer. You may show a short command or snippet if useful, but do not do the
colleague's whole task for them -- just answer the specific question asked."""


def ask_expert(question: str, model: str = "haiku") -> str:
    """Ask the proctor a question. Returns the proctor's answer text."""
    result = subprocess.run(
        [
            "claude", "-p", question,
            "--model", model,
            "--system-prompt", PROCTOR_SYSTEM_PROMPT,
            "--allowedTools", "WebSearch,WebFetch",
            "--output-format", "json",
        ],
        capture_output=True, text=True, timeout=120,
    )
    if result.returncode != 0:
        return f"(proctor error: {result.stderr.strip()[:300]})"
    try:
        data = json.loads(result.stdout)
    except json.JSONDecodeError:
        return f"(proctor returned non-JSON output: {result.stdout[:300]})"
    return data.get("result", "(no answer text returned)")
