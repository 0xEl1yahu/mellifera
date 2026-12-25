#!/bin/bash
# Step 6, launching from Go: the repo's own engine tests with the frozen worker, then Lean and Bend from a throwaway launcher.
W=$(cd "$(dirname "$0")/../.." && pwd -P); T=$W/results/trial; S=$T/perf; mkdir -p $S; cd $T
python3 - <<'P'
from trial import *
r=record(1200,[],[range(1200)]); open(T+'/perf/big.txt','w').write(as_schedule(r)); open(T+'/perf/small.txt','w').write('1 2 1 0 0 1 0 1\n'); open(T+'/perf/broken.txt','w').write('1 2 1 0 0 1 0 -1\n')
P
ls -l $S/big.txt | awk '{print "large input bytes",$5}'
for t in lean bend; do a=; [ $t = bend ] && a="+RTS --threads 1 -RTS"; p="$(bash $W/shared/sandbox.sh profile $t)"
  echo "$t normal: $(./launch try /usr/bin/sandbox-exec $S/small.txt -p "$p" $T/bin/$t $a | tr '\n' '|')"
  echo "$t refused input: $(./launch try /usr/bin/sandbox-exec $S/broken.txt -p "$p" $T/bin/$t $a 2>&1 | tr '\n' '|')"
  echo "$t large input: $(./launch try /usr/bin/sandbox-exec $S/big.txt -p "$p" $T/bin/$t $a | awk 'NR==1{s=$0} NR>1&&NF==1&&$1==NR-2{n++} END{print s", "n+0" of 1200 waves right"}')"
  echo "$t missing: $(./launch try $T/bin/no-such-$t $S/small.txt)"
done
echo "crash: $(./launch try /bin/sh $S/small.txt -c 'kill -SEGV $$')"
(echo "hang: $(./launch try /bin/sh $S/small.txt -c 'exec sleep 90')") &
cd $W/lean && MELLIFERA_GRAPH_RUST=$T/bin/rust go test -count=1 -v -run 'TestEngine|TestAnalyzeShuffledDAGs|TestEvaluate|TestLoad|TestAreaRule|TestCorpus' ./internal/work/ ./internal/graph/ > $T/logs/6-go.txt 2>&1; echo "go exit $?; passed $(grep -c -- '--- PASS' $T/logs/6-go.txt) failed $(grep -c -- '--- FAIL' $T/logs/6-go.txt) skipped $(grep -c -- '--- SKIP' $T/logs/6-go.txt)"; grep -E '^(--- (FAIL|SKIP)|--- PASS|ok|FAIL)' $T/logs/6-go.txt
wait
