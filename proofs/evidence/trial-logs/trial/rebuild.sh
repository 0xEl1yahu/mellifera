#!/bin/bash
# Rebuilds Lean and Bend programs from a copy of the committed source; the result must equal the frozen program.
W=$(cd "$(dirname "$0")/../.." && pwd -P)
one() { d=$W/rebuild-$1; mkdir -p $d/proofs; git -C $W/$1 archive HEAD proofs/$1 | tar -x -C $d; bash $d/proofs/$1/build.sh >$W/results/trial/logs/rebuild-$1.log 2>&1; cmp -s $d/proofs/$1/build/waves $W/results/trial/bin/$1 && echo "$1: identical" || echo "$1: DIFFERENT $(shasum -a 256 < $d/proofs/$1/build/waves)"; rm -rf $d; }
one lean & one bend & wait
