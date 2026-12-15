#!/usr/bin/env bash
# Installs the Mellifera instructions as a skill, in ~/.claude/skills/mellifera.
# Run it again to update them.
set -euo pipefail

from="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
to="$HOME/.claude/skills/mellifera"

mkdir -p "$to"
cp "$from/skills/mellifera/SKILL.md" "$to/SKILL.md"
echo "Installed $to/SKILL.md"

if ! command -v mellifera >/dev/null; then
  echo "The mellifera command isn't on your PATH yet. To install it:"
  echo "  (cd \"$from\" && go install ./cmd/mellifera)"
  echo "If it still isn't found after that, add $(go env GOPATH 2>/dev/null || echo "$HOME/go")/bin to your PATH."
fi
