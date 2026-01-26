#!/bin/bash

# SessionStart hook to install required Go tools if not present

# Install Go tools from .go-tools file (quiet mode for hooks)
"$CLAUDE_PROJECT_DIR/scripts/install-go-tools.sh" --quiet

exit 0
