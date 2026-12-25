#!/bin/bash
# Runs a command in the pinned Rattle image: x86-64 emulated, no network, sees only DIR (mounted at /src).
# usage: rattle.sh DIR command...
dir=$(cd "$1" && pwd); shift
exec docker run --rm -i --platform linux/amd64 --network none --cap-drop ALL --security-opt no-new-privileges -v "$dir":/src \
  ghcr.io/rattle-tools/rattle@sha256:9786faaf086caa04caf3fe64127c41d73af601261d56923664b99c30f3c82944 "$@"
