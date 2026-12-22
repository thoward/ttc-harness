#!/bin/sh
# Make a docset from ttc's user docs at a git ref: README.md, SPEC.md, CHANGELOG.md and docs/*.md.
# Usage: products/ttc/tools/docset.sh <ref> [name]   (name defaults to the ref, e.g. v0.2.0)
#
# The docs are flattened into one folder, because a participant's docset is itself its docs/ folder:
# the repo's docs/commands.md is then docs/commands.md in the participant's copy too, not
# docs/docs/commands.md. Links between the pages are rewritten to match.
set -eu
ref=$1
name=${2:-$1}
root=$(git rev-parse --show-toplevel)
dest="$root/products/ttc/docsets/$name"
if [ -e "$dest" ]; then echo "docset $name already exists: $dest" >&2; exit 1; fi
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$root" archive "$ref" README.md SPEC.md CHANGELOG.md docs | tar -x -C "$tmp"
mkdir -p "$dest"
for f in "$tmp"/README.md "$tmp"/SPEC.md "$tmp"/CHANGELOG.md; do
  sed -e 's#](docs/#](#g' "$f" > "$dest/$(basename "$f")"
done
for f in "$tmp"/docs/*.md; do
  sed -e 's#](\.\./#](#g' "$f" > "$dest/$(basename "$f")"
done
printf 'ref: %s\ncommit: %s\n' "$ref" "$(git -C "$root" rev-parse "$ref^{commit}")" > "$dest/.source"
echo "docset $name: $(ls "$dest"/*.md | wc -l | tr -d ' ') pages from $ref"
