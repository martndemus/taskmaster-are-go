#!/bin/bash

# Install Go tools listed in .go-tools file
# Usage: scripts/install-go-tools.sh [--quiet]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

quiet_flag=""
for arg in "$@"; do
  case "$arg" in
    --quiet) quiet_flag="--quiet" ;;
  esac
done

GO_TOOLS_FILE="$PROJECT_DIR/.go-tools"

if [ ! -f "$GO_TOOLS_FILE" ]; then
  echo "Error: $GO_TOOLS_FILE not found" >&2
  exit 1
fi

while IFS= read -r install_path || [ -n "$install_path" ]; do
  # Skip empty lines and comments
  [[ -z "$install_path" || "$install_path" =~ ^[[:space:]]*# ]] && continue

  # Extract tool name from install path (last component before @version)
  tool_name=$(basename "${install_path%@*}")

  "$SCRIPT_DIR/lib/install-go-tool.sh" "$tool_name" "$install_path" $quiet_flag
done < "$GO_TOOLS_FILE"
