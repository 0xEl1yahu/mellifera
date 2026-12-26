#!/bin/bash
h=$(mktemp -d); HOME=$h bash /Users/elibelilty/Projects/go-harnesstool/.worktrees/perf-bend/proofs/bend/check.sh; r=$?; ls $h/.bend/bendtt/*/bendtt >/dev/null || r=9; rm -rf "$h"; exit $r
