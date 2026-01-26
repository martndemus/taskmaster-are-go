#!/bin/bash

# SessionStart hook to install shellcheck via apt-get (no sudo)
# This is used in container/codespace environments where sudo isn't needed

# Use shared script with --no-sudo for container environments
"$CLAUDE_PROJECT_DIR/scripts/lib/install-shellcheck.sh" --no-sudo

exit 0
