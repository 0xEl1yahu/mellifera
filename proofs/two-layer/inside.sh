#!/bin/bash -p
# Runs in the container as nobody: check the tools, then let Bend and its kernel judge ENTRY.bend.
# Exit 0 proved, 1 refused, 3 no verdict, 4 tools don't match, 124 out of time.
set -u
PATH=/usr/bin:/bin; unset IFS
cd /trust && [ "$(sha256sum < SUMS)" = "$1  -" ] && sha256sum --quiet --strict -c SUMS >&2 || { echo "tools don't match" >&2; exit 4; }
mkdir /tmp/w /tmp/h && cp /in/*.bend /tmp/w/ && cd /tmp/w || exit 4
env -i PATH=/usr/bin:/bin HOME=/tmp/h TMPDIR=/tmp BENDTT=/trust/kernel BEND_NO_TELEMETRY=1 \
  timeout -k 2 "$2" /trust/bend/bin/bend ENTRY.bend --verdict > /tmp/out 2>&1
rc=$?
head -c 4000 /tmp/out
[ $rc = 124 ] && exit 124
[ $rc = 137 ] && exit 137
[ $rc = 0 ] && [ "$(cat /tmp/out)" = "ALL PROOFS CHECK" ] && exit 0
# Only a stated failure counts as a refusal. A crash, or a proof the kernel can't express, says nothing either way.
[ "$(head -n 1 /tmp/out)" = "SOME PROOFS FAIL" ] && ! grep -qE 'BendTT( infrastructure:|: out of scope)' /tmp/out && exit 1
exit 3
