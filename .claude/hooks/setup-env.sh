#!/bin/bash

# SessionStart hook to add Go bin path to environment
# This ensures Go tools installed via 'go install' are available

if [ -n "$CLAUDE_ENV_FILE" ]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  PROJECT_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"

  "$PROJECT_DIR/scripts/ensure-go-bin-path.sh" --export >> "$CLAUDE_ENV_FILE"
fi

exit 0
