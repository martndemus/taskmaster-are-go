#!/bin/bash

# Reusable script to install a Go tool if not already installed
# Usage: scripts/lib/install-go-tool.sh <tool_name> <install_path> [--quiet]
#
# Examples:
#   scripts/lib/install-go-tool.sh golangci-lint github.com/golangci/golangci-lint/cmd/golangci-lint@latest
#   scripts/lib/install-go-tool.sh yamlfmt github.com/google/yamlfmt/cmd/yamlfmt@latest --quiet

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Ensure Go bin is in PATH
# shellcheck source=ensure-go-bin-path.sh
source "$SCRIPT_DIR/ensure-go-bin-path.sh"

tool_name="${1:-}"
install_path="${2:-}"
quiet="${3:-}"

if [ -z "$tool_name" ] || [ -z "$install_path" ]; then
  echo "Usage: $0 <tool_name> <install_path> [--quiet]" >&2
  exit 1
fi

log() {
  if [ "$quiet" != "--quiet" ]; then
    echo "$@"
  fi
}

if command -v "$tool_name" &> /dev/null; then
  log "✓ $tool_name is already installed"
  exit 0
fi

log "Installing $tool_name..."
go install "$install_path"

if command -v "$tool_name" &> /dev/null; then
  log "✓ $tool_name installed successfully"
else
  echo "Error: Failed to install $tool_name" >&2
  exit 1
fi
