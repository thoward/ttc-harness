"""The proctor: an unrestricted expert the reader can ask questions of.

Per the corrected methodology (see the blog post this harness accompanies): the proctor is NOT a
second, stricter copy of the docs. It's a stand-in for the real expert a user would actually reach
out to -- an engineer, a peer, a support person -- with its own knowledge, the open internet, and
(where applicable) read access to source. It is explicitly NOT shown the task's answer key or
check.py, so it can't "cheat" by reading the oracle.

This module is product-agnostic by design: it knows nothing about Tailscale, Kubernetes, or any
other specific product. The proctor's framing (what it's an expert *in*) comes from the task
being run -- see each task's `proctor_prompt.md`. If a task doesn't supply one, GENERIC_FALLBACK
below is used, but a real task should always supply its own.

Every question routed through here counts as one ILF (Independent Learning Factor) event, counted
by the caller in run_study.py -- this module just answers.
"""
import json
import subprocess
import tempfile

GENERIC_FALLBACK_PROMPT = """You are answering a question from a colleague who is trying to
complete a documentation-driven task. Answer as a real subject-matter expert would: use your own
knowledge, and use web search/fetch if you need to check current documentation or source. Give a
direct, concise answer. You may show a short command or snippet if useful, but do not do the
colleague's whole task for them -- just answer the specific question asked."""


def ask_expert(question: str, system_prompt: str = GENERIC_FALLBACK_PROMPT, model: str = "haiku") -> dict:
    """Ask the proctor a question, framed by `system_prompt` (task-supplied).

    Returns {"answer": str, "cost_usd": float}. The proctor's own API cost is real spend on top
    of the reader's -- callers must add it in rather than silently dropping it, since a run that
    needed help genuinely costs more than one that didn't."""
    # Run from an empty temp directory with only web tools, so the proctor can't read this repo's
    # answer keys (Claude Code allows read-only file tools in its working directory by default).
    with tempfile.TemporaryDirectory(prefix="ttc-proctor-") as cwd:
        result = subprocess.run(
            [
                "claude", "-p", question,
                "--model", model,
                "--system-prompt", system_prompt,
                "--tools", "WebSearch,WebFetch",
                "--allowedTools", "WebSearch,WebFetch",
                "--strict-mcp-config", "--setting-sources", "",
                "--output-format", "json",
            ],
            cwd=cwd, capture_output=True, text=True, timeout=300,
        )
    if result.returncode != 0:
        return {"answer": f"(proctor error: {result.stderr.strip()[:300]})", "cost_usd": 0.0}
    try:
        data = json.loads(result.stdout)
    except json.JSONDecodeError:
        return {"answer": f"(proctor returned non-JSON output: {result.stdout[:300]})", "cost_usd": 0.0}
    return {
        "answer": data.get("result", "(no answer text returned)"),
        "cost_usd": data.get("total_cost_usd", 0.0),
    }
