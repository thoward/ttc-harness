#!/bin/sh
# Make a docset from ttc's own user docs at a git ref: README.md, SPEC.md, CHANGELOG.md and docs/.
# Usage: products/ttc/tools/docset.sh <ref> <name>   e.g. v0.2.0 v0-2-0 (docset names can't contain dots)
set -eu
ref=$1
name=$2
root=$(git rev-parse --show-toplevel)
dest="$root/products/ttc/docsets/$name"
if [ -e "$dest" ]; then echo "docset $name already exists: $dest" >&2; exit 1; fi
mkdir -p "$dest"
git -C "$root" archive "$ref" README.md SPEC.md CHANGELOG.md docs | tar -x -C "$dest"
printf 'ref: %s\ncommit: %s\n' "$ref" "$(git -C "$root" rev-parse "$ref^{commit}")" > "$dest/.source"
echo "docset $name: $(find "$dest" -name '*.md' | wc -l | tr -d ' ') files from $ref"
