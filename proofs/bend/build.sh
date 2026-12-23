#!/bin/bash
# Builds the program into build/waves.
set -euo pipefail
cd "$(dirname "$0")"
source ../../../shared/env.sh
mkdir -p build
bend main.bend -o build/waves
