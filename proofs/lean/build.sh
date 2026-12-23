#!/bin/bash
# Builds build/waves from Waves.lean and Main.lean.
set -euo pipefail
cd "$(dirname "$0")"
source ../../../shared/env.sh
mkdir -p build
export LEAN_PATH=build
lean -o build/Waves.olean -i build/Waves.ilean -c build/Waves.c Waves.lean
lean -o build/Main.olean -i build/Main.ilean -c build/Main.c Main.lean
leanc -O3 -DNDEBUG -o build/waves build/Waves.c build/Main.c
