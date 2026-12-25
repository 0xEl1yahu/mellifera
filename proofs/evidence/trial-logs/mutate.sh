#!/bin/bash
# usage: mutate.sh NAME TOOL FILE OLD NEW : plants one bug in a throwaway copy; the check must fail
W=/Users/elibelilty/Projects/go-harnesstool/.worktrees; d=$W/mut-$1; mkdir -p $d/proofs; cp -R $W/$2/proofs/$2 $d/proofs/$2
python3 -I - "$d/proofs/$2/$3" "$4" "$5" <<'P' || { echo "$1: PATTERN NOT FOUND"; rm -rf $d; exit; }
import sys; f,o,n=sys.argv[1:]; s=open(f).read(); assert s.count(o)==1,s.count(o); open(f,'w').write(s.replace(o,n))
P
log=$W/results/trial/logs/mut-$1.log; if PROJ=$(cd $d/proofs/$2 && pwd -P) bash $W/shared/sandbox.sh check $2 bash check.sh --clean >$log 2>&1; then echo "$1: ACCEPTED"; else echo "$1: rejected | $(grep -m1 -iE "error|mismatch|fail|✗|expected" $log | cut -c1-140)"; fi; rm -rf $d
