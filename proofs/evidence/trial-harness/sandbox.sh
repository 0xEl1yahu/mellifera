#!/bin/bash
# Runs a command for one proof tool inside macOS's own sandbox. No network in either mode.
#   sandbox.sh check lean|bend COMMAND...   reads its project and toolchain; writes only its build/ and a temp folder
#   sandbox.sh run   lean|bend|rust ARGS... runs the frozen program in results/trial/bin: reads only the program, writes nothing
#   sandbox.sh profile lean|bend|rust      prints the rules `run` uses
# PROJ=folder makes `check` use a throwaway copy of the project.
# Everything else in the home folder, /tmp and other disks is unreadable, so test cases reach a program only on stdin.
set -euo pipefail
W=$(cd "$(dirname "$0")/.." && pwd -P); mode=$1; tool=$2; shift 2
case $mode-$tool in check-lean|check-bend) P=${PROJ:-$W/$tool/proofs/$tool};; run-lean|run-bend|run-rust|profile-lean|profile-bend|profile-rust) P=$W/results/trial/bin/$tool;; *) echo "check lean|bend, or run lean|bend|rust" >&2; exit 2;; esac
 H=$(cd ~ && pwd -P)
common="(version 1)(allow default)(deny network*)
(deny file-read* file-write* (subpath \"$H\") (subpath \"/private/tmp\") (subpath \"/private/var/tmp\") (subpath \"/private/var/folders\") (subpath \"/Volumes\"))
(deny file-write*)(allow file-write* (literal \"/dev/null\") (literal \"/dev/tty\") (literal \"/dev/stdout\") (literal \"/dev/stderr\"))"
up=""; d=$P; while [ "$d" != / ]; do up="$up (literal \"$d\")"; d=$(dirname "$d"); done
common="$common(allow file-read-metadata $up)"
if [ "$mode" != check ]; then
  rules="$common(allow file-read* (literal \"$P\"))"
  [ "$mode" = profile ] && { printf %s "$rules"; exit; }
  cd /; exec env -i PATH=/usr/bin:/bin sandbox-exec -p "$rules" "$P" "$@"
fi
T=$(mktemp -d); T=$(cd "$T" && pwd -P); trap 'rm -rf "$T"' EXIT
if [ $tool = lean ]; then tc="(subpath \"$W/toolchains/elan\")"; else tc="(subpath \"$W/toolchains/bend\") (subpath \"$W/toolchains/elan\") (subpath \"$H/.bend\")"; fi
cd "$P"
env -i HOME="$H" TMPDIR="$T" PATH=/usr/bin:/bin:/usr/sbin:/sbin sandbox-exec -p "$common
(allow file-read-metadata (literal \"$W/shared\") (literal \"$W/toolchains\") (literal \"$T\") (literal \"/private/tmp\") (literal \"/private/var/tmp\"))
(allow file-read* (subpath \"$P\") (literal \"$W/shared/env.sh\") $tc (subpath \"$T\"))
(allow file-write* (subpath \"$P/build\") (subpath \"$T\"))
; bash here-documents and Apple's clang launcher ignore TMPDIR, so allow just their own temp files
(allow file-read* file-write* (regex #\"^/private/(var/)?tmp/sh-thd-\") (regex #\"^/private/var/folders/.*/T/xcrun_db\"))" "$@"
