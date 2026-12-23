#!/bin/bash
# Checks every proof from the sources. Exit 0 only if all of it passes.
#   --clean  delete this project's build output first
#   --full   also have Lean's kernel re-check Lean's own library from nothing (about 30 s)
set -euo pipefail
cd "$(dirname "$0")"
source ../../../shared/env.sh
full=no
for arg in "$@"; do
  case $arg in
    --clean) rm -rf build ;;
    --full) full=yes ;;
    *) echo "unknown option: $arg" >&2; exit 2 ;;
  esac
done
mkdir -p build
export LEAN_PATH=build
theorems="T1_check_sound T2_check_complete T3_terminates T4_schedule_right T5_stuck_honest T6_no_pointless_wait schedule_bad_iff"

# 1. Prove everything from source. A `sorry` is a warning, and warnings are errors here.
for f in Spec Waves CheckProof ScheduleProof; do
  lean -DwarningAsError=true -o build/$f.olean $f.lean
done

# 2. Show the statements and axioms; allow only Lean's three standard axioms.
lean Audit.lean | tee build/audit.txt
ok='depends on axioms: [propext, Classical.choice, Quot.sound]'
for t in $theorems; do
  grep -qF "'$t' $ok" build/audit.txt || { echo "FAIL: axioms of $t" >&2; exit 1; }
done

# 3. Lean's kernel checks the compiled proofs again, away from the elaborator.
bin=$(lean --print-prefix)/bin
"$bin/leanchecker" Spec Waves CheckProof ScheduleProof

# 4. nanoda, a separate kernel written in Rust, checks the theorems and all they rest on,
#    library included, and refuses any other axiom.
"$bin/leanexport" ScheduleProof -- $theorems > build/export.txt
test -s build/export.txt
printf '%s\n' '{"export_file_path": "build/export.txt", "unpermitted_axiom_hard_error": true,
 "permitted_axioms": ["propext", "Classical.choice", "Quot.sound"],
 "nat_extension": true, "string_extension": true}' > build/nanoda.json
"$bin/nanoda_bin" build/nanoda.json

if [ $full = yes ]; then "$bin/leanchecker" --fresh ScheduleProof; fi
echo "all proofs checked"
