#!/bin/bash

# SessionStart hook to add Go bin path to environment
# This ensures Go tools installed via 'go install' are available

if [ -n "$CLAUDE_ENV_FILE" ] && [ -n "$CLAUDE_PROJECT_DIR" ]; then
  "$CLAUDE_PROJECT_DIR/scripts/lib/ensure-go-bin-path.sh" --export >> "$CLAUDE_ENV_FILE"
fi

exit 0
