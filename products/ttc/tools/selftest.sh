#!/bin/bash
# Grade the hidden answers with a study (default: the reference Brewlog study), as the checks do.
# Usage: tools/selftest.sh [study-dir]     (needs ttc on PATH, or $TTC)
cd "$(dirname "$0")/.."
dir=${1:-brewlog}
while read -r task flags expected; do
  printf '%-14s ' "$task"
  [ "$flags" = - ] && flags=
  TTC_WORKDIR=$dir python3 checks/grade.py --task "$task" $flags $expected
done <<'LIST'
set-ratio - competent=competent ratio-as-string=wrong grind-changed=wrong recipe-instead=wrong unchanged=no-answer
set-temp - competent=competent temp-as-string=wrong ratio-changed=wrong unchanged=no-answer
default-grind - right=competent medium=wrong fine=wrong edited=wrong
add-recipe --require-api --require-checker competent=competent extra-coarse=wrong duplicate=wrong in-defaults=wrong unchanged=no-answer
LIST
