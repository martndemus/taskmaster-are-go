#!/bin/bash

# SessionStart hook to install beads if not present

if ! command -v bd >/dev/null 2>&1; then
  echo "Installing beads..."
  curl -fsSL https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh | bash
else
  echo "beads already installed ($(bd version 2>/dev/null | head -1))"
fi

exit 0
