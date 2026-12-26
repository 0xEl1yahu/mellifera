#!/bin/bash
echo "-- edit $RANDOM" >> /Users/elibelilty/Projects/go-harnesstool/.worktrees/perf-lean/proofs/lean/ScheduleProof.lean
exec bash /Users/elibelilty/Projects/go-harnesstool/.worktrees/shared/sandbox.sh check lean bash check.sh
