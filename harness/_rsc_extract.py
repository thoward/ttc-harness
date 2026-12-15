#!/usr/bin/env python3
"""Extract real page text from a Tailscale docs page's Next.js RSC flight payload.

This parses the server-rendered React element tree embedded in self.__next_f.push(...) script
chunks and walks it to reconstruct the actual page content as markdown -- no LLM summarization,
no paraphrasing, just deterministic extraction of the real text that's really in the page.
"""
import json
import re
import sys


def find_prose_root(node):
    """Depth-first search for the element whose className contains 'ts-prose'."""
    if isinstance(node, list):
        if len(node) == 4 and node[0] == "$":
            props = node[3] if isinstance(node[3], dict) else {}
            cls = props.get("className", "")
            if isinstance(cls, str) and "ts-prose" in cls:
                return node
        for item in node:
            found = find_prose_root(item)
            if found is not None:
                return found
    elif isinstance(node, dict):
        for v in node.values():
            found = find_prose_root(v)
            if found is not None:
                return found
    return None


def element(node):
    """If node is a ["$", tag, key, props] element tuple, return (tag, props); else None."""
    if isinstance(node, list) and len(node) == 4 and node[0] == "$" and isinstance(node[1], str):
        return node[1], (node[3] if isinstance(node[3], dict) else {})
    return None


def find_child_tag(props, tag_name):
    children = props.get("children")
    items = children if isinstance(children, list) and children and isinstance(children[0], list) else [children]
    # children may itself be a single element tuple, not a list of them
    if element(children) is not None:
        items = [children]
    elif isinstance(children, list):
        items = children
    else:
        items = []
    for item in items:
        el = element(item)
        if el and el[0] == tag_name:
            return item
    return None


def render_table(props):
    thead = find_child_tag(props, "thead")
    tbody = find_child_tag(props, "tbody")
    rows_md = []
    ncols = 0
    if thead is not None:
        tr = find_child_tag(element(thead)[1], "tr") if element(thead) else None
        if tr is not None:
            tr_props = element(tr)[1]
            cells = tr_props.get("children")
            cell_list = cells if isinstance(cells, list) and (not cells or element(cells[0]) is not None or isinstance(cells[0], list)) else [cells]
            header_texts = []
            for cell in cell_list:
                el = element(cell)
                if el:
                    header_texts.append(render(el[1].get("children")).strip())
            if header_texts:
                ncols = len(header_texts)
                rows_md.append("| " + " | ".join(header_texts) + " |")
                rows_md.append("|" + "|".join([" --- "] * ncols) + "|")
    if tbody is not None:
        tbody_props = element(tbody)[1]
        trs = tbody_props.get("children")
        tr_list = trs if isinstance(trs, list) else [trs]
        for tr in tr_list:
            el = element(tr)
            if not el:
                continue
            cells = el[1].get("children")
            cell_list = cells if isinstance(cells, list) else [cells]
            texts = []
            for cell in cell_list:
                cel = element(cell)
                if cel:
                    texts.append(render(cel[1].get("children")).strip().replace("\n", " "))
            if texts:
                rows_md.append("| " + " | ".join(texts) + " |")
    return "\n\n" + "\n".join(rows_md) + "\n"


def render(node, list_depth=0):
    if node is None or node is False or node is True:
        return ""
    if isinstance(node, str):
        if node.startswith("$L"):
            return ""
        return node
    if isinstance(node, (int, float)):
        return ""
    if isinstance(node, list):
        el = element(node)
        if el:
            tag, props = el
            if tag == "table":
                return render_table(props)
            level = props.get("level")
            if isinstance(level, int) and 1 <= level <= 6 and isinstance(props.get("children"), str):
                # Dynamic heading component (e.g. "$L18"), not a literal h1-h6 tag -- the
                # heading level lives in the "level" prop instead of the tag name.
                return f"\n\n{'#' * level} {props['children'].strip()}\n"
            children = props.get("children")
            inner = render(children, list_depth)
            if tag == "h1":
                return f"\n\n# {inner.strip()}\n"
            if tag == "h2":
                return f"\n\n## {inner.strip()}\n"
            if tag == "h3":
                return f"\n\n### {inner.strip()}\n"
            if tag == "h4":
                return f"\n\n#### {inner.strip()}\n"
            if tag == "p":
                return f"\n\n{inner.strip()}\n"
            if tag in ("strong", "b"):
                return f"**{inner}**"
            if tag in ("em", "i"):
                return f"*{inner}*"
            if tag == "code":
                return f"`{inner}`"
            if tag == "pre":
                return f"\n\n```\n{inner.strip()}\n```\n"
            if tag == "a":
                href = props.get("href", "")
                return f"[{inner}]({href})"
            if tag == "li":
                prefix = "  " * list_depth + "- "
                return f"\n{prefix}{inner.strip()}"
            if tag in ("ul", "ol"):
                return render(children, list_depth + 1)
            if tag == "br":
                return "\n"
            return inner
        return "".join(render(item, list_depth) for item in node)
    if isinstance(node, dict):
        children = node.get("children")
        if children is not None:
            return render(children, list_depth)
        return ""
    return ""


def extract_chunks(html_path):
    html = open(html_path).read()
    raw_chunks = re.findall(r"self\.__next_f\.push\(\[1,\"(.*?)\"\]\)", html, re.DOTALL)
    parsed = []
    for c in raw_chunks:
        decoded = c.encode().decode("unicode_escape")
        m = re.match(r"^[0-9a-f]+:(.*)$", decoded, re.DOTALL)
        body = m.group(1) if m else decoded
        try:
            parsed.append(json.loads(body))
        except Exception:
            continue
    return parsed


def main(html_path):
    chunks = extract_chunks(html_path)
    for chunk in chunks:
        root = find_prose_root(chunk)
        if root is not None:
            text = render(root)
            text = re.sub(r"\n{3,}", "\n\n", text).strip()
            print(text)
            return
    print("NO ts-prose ROOT FOUND", file=sys.stderr)
    sys.exit(1)


if __name__ == "__main__":
    main(sys.argv[1])
