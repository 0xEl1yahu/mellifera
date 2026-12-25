#!/bin/bash
# Checks every proof from the sources with the kernel that is itself proved
# (bend --verdict). Exit 0 only if every file passes and nothing is skipped.
# --clean first deletes this project's own build output.
set -uo pipefail
cd "$(dirname "$0")"
source ../../../shared/env.sh
[ "${1:-}" = "--clean" ] && rm -rf build
bad=0
if grep -nE '@unsafe|^ *def [A-Za-z_.0-9]+\?|\?[A-Za-z]|import "' spec.bend code.bend proof.bend examples.bend; then
  echo "FAIL: an unproved escape is present"; bad=1
fi
for f in proof.bend examples.bend; do
  out=$(bend "$f" --verdict 2>&1); rc=$?
  echo "$f: $(echo "$out" | head -20)"
  if [ $rc -ne 0 ] || [ "$out" != "ALL PROOFS CHECK" ]; then bad=1; fi
done
# The theorems must be there, stated and proved.
for t in T1_sound T2_complete T3_never_limit T4_right T5_honest T6_no_waste not_bad; do
  grep -q "^law $t:" proof.bend && grep -q "^def $t(" proof.bend || { echo "FAIL: $t missing"; bad=1; }
done
exit $bad
