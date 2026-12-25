#!/bin/bash
# Builds the program with every proof checked, and copies it to build/waves. It is a Linux program.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p build
docker exec rattle-trial bazel build --noshow_progress --ui_event_filters=-info --show_result=0 //cli:cli
docker exec rattle-trial cp -f build/bazel-bin/cli/cli build/waves
