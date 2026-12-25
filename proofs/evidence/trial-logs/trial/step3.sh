#!/bin/bash
W=$(cd "$(dirname "$0")/../.." && pwd -P); cd $W; L=results/trial/logs
for t in lean bend; do (bash shared/sandbox.sh check $t bash check.sh --clean >$L/3-check-$t.log 2>&1; r=$?; echo "$t full check: exit $r | $(tail -1 $L/3-check-$t.log)") & done; wait
bash results/mutants.sh
echo "escape hatches in source (want none):"; grep -nE '\b(sorry|admit|native_decide|axiom|extern|implemented_by|unsafe)\b' lean/proofs/lean/*.lean; grep -nE '@unsafe|extern|trusted' bend/proofs/bend/*.bend; echo end
