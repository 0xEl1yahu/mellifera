#!/bin/bash
echo "# edit $RANDOM" >> /Users/elibelilty/Projects/go-harnesstool/.worktrees/perf-bend/proofs/bend/proof.bend
exec bash /Users/elibelilty/Projects/go-harnesstool/.worktrees/shared/sandbox.sh check bend bash check.sh
