#!/bin/bash

# SessionStart hook to add Go bin path to environment
# This ensures Go tools installed via 'go install' are available

if [ -n "$CLAUDE_ENV_FILE" ]; then
  GOPATH=$(go env GOPATH 2>/dev/null || echo "$HOME/go")
  echo "export PATH=\"\$PATH:$GOPATH/bin\"" >> "$CLAUDE_ENV_FILE"
fi

exit 0
