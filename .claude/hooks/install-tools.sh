#!/bin/bash

# SessionStart hook to install required Go tools if not present

# Load centralized tool list
# shellcheck source=../../scripts/lib/go-tools.sh
source "$CLAUDE_PROJECT_DIR/scripts/lib/go-tools.sh"

# Install Go tools using shared script and centralized list (quiet mode for hooks)
for tool_entry in "${GO_TOOLS[@]}"; do
  IFS='|' read -r tool_name install_path <<< "$tool_entry"
  "$CLAUDE_PROJECT_DIR/scripts/lib/install-go-tool.sh" "$tool_name" "$install_path" --quiet
done

exit 0
