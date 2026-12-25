#!/bin/bash
# Checks every proof with the build that gives a verdict. `--clean` first deletes this project's own output, so that
# its proofs are checked again. The toolchain's proofs of its own library come from the image's cache.
set -euo pipefail
cd "$(dirname "$0")"
bazel() { docker exec rattle-trial bazel "$@"; }
if [ "${1:-}" = --clean ]; then
    bazel clean
    rm -f build/waves
fi
# No way around a proof may be in our files.
if grep -rnE 'proved *= *False|unproved|axioms? *=|^ *axiom |requires\*|unsafe|\?[a-z]' \
    waves cli --include='*.antt' --include='*.rt' --include='*.bazel' | grep -v 'get_elem?'; then
    echo "check.sh: the lines above would weaken the verdict" >&2
    exit 1
fi
bazel build --noshow_progress --show_result=0 //waves:waves //cli:cli
echo "every proof checks"
