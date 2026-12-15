#!/usr/bin/env bash
# Installs the Mellifera instructions as a skill, in ~/.claude/skills/mellifera,
# and the mellifera command with `go install`. Run it again to update both.
set -euo pipefail

from="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
to="$HOME/.claude/skills/mellifera"

mkdir -p "$to"
cp "$from/skills/mellifera/SKILL.md" "$to/SKILL.md"
echo "Installed $to/SKILL.md"

if ! command -v go >/dev/null; then
  echo "Go isn't installed, so the mellifera command was not built."
  echo "Install Go, then run this script again."
else
  if (cd "$from" && go install ./cmd/mellifera); then
    gobin="$(go env GOBIN)"
    if [ -z "$gobin" ]; then
      gopath="$(go env GOPATH)"
      gobin="${gopath%%:*}/bin"
    fi
    installed="$gobin/mellifera"
    echo "Installed $installed"
    "$installed" version

    found="$(command -v mellifera || true)"
    if [ "$found" != "$installed" ]; then
      echo "Warning: the mellifera on your PATH is ${found:-missing}," >&2
      echo "but the one just installed is $installed." >&2
      echo "Add this line to your shell profile (e.g. ~/.zshrc), then open a new shell:" >&2
      echo "  export PATH=\"$gobin:\$PATH\"" >&2
    fi
  else
    echo "Warning: go install ./cmd/mellifera failed; the skill is installed but the command is not." >&2
  fi
fi
