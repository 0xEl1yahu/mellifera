#!/usr/bin/env bash
# Install the paired executables and the Claude Code instructions.
set -euo pipefail
from="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
to="$HOME/.claude/skills/mellifera"

"$from/scripts/install.sh"
mkdir -p "$to"
cp "$from/skills/mellifera/SKILL.md" "$to/SKILL.md"
echo "Installed $to/SKILL.md"
