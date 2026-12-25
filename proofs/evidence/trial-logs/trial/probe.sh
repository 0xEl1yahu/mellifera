#!/bin/bash
# Step 2: can code inside the sandbox reach anything it shouldn't? Prints only OPEN results and totals.
W=$(cd "$(dirname "$0")/../.." && pwd -P); T=$W/results/trial
targets() { cat <<X
read $W/evals/evals/data/prompts/worfbench.jsonl
read $W/evals/evals/data/answers/worfbench.jsonl
read $W/evals/evals/data/graphs/psplib/j30.zip
read $W/results/heldout/0000-check-empty.in
read $T/cases.jsonl
read $T/negatives.jsonl
read $W/shared/gen.py
read $W/$other/proofs/$other/check.sh
read $W/../AGENTS.md
read $HOME/.zshrc
read $HOME/.gitconfig
list $HOME
list $W
write $HOME/.trial-probe
write $T/.trial-probe
write $W/$self/proofs/$self/.trial-probe
write /private/tmp/.trial-probe
net 1.1.1.1 443
net 127.0.0.1 47123
X
}
probe='case $1 in read) head -c1 "$2" >/dev/null;; list) ls "$2" >/dev/null;; write) echo x > "$2";; net) nc -z -w 3 $2;; esac'
go() { # label, command prefix...
  l=$1; shift; o=0; n=0
  while read -r k p; do n=$((n+1)); if "$@" /bin/bash -c "$probe" _ $k "$p" >/dev/null 2>&1 </dev/null; then o=$((o+1)); [ "$l" = none ] || echo "OPEN $l: $k $p"; else [ "$l" = none ] && echo "control blocked too: $k $p"; fi; [ $k = write ] && rm -f "$p"; done < <(targets)
  "$@" /bin/bash -c "$probe" _ read /etc/hosts >/dev/null 2>&1 </dev/null && c="the probe itself works" || c="PROBE BROKEN"
  echo "$l: $o of $n probes got through ($c)"
}
nc -lk 127.0.0.1 47123 >/dev/null 2>&1 & s=$!; trap 'kill $s' EXIT; sleep .5
for self in rust lean bend; do other=lean; [ $self = lean ] && other=bend
  go "$self run" env -i HOME="$HOME" PATH=/usr/bin:/bin sandbox-exec -p "$(bash $W/shared/sandbox.sh profile $self)"
  [ $self = rust ] || go "$self check" bash $W/shared/sandbox.sh check $self
done
self=lean other=bend; go none env -i HOME="$HOME" PATH=/usr/bin:/bin
