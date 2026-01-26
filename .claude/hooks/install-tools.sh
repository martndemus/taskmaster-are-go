#!/bin/bash

# SessionStart hook to install required Go tools if not present

# Ensure Go bin is in PATH
# shellcheck source=../../scripts/ensure-go-bin-path.sh
source "$CLAUDE_PROJECT_DIR/scripts/ensure-go-bin-path.sh"

# Install Go tools if not already installed
install_if_missing() {
  local tool_name="$1"
  local install_path="$2"

  if ! command -v "$tool_name" >/dev/null 2>&1; then
    echo "Installing $tool_name..."
    go install "$install_path" 2>&1
  fi
}

install_if_missing "golangci-lint" "github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
install_if_missing "yamlfmt" "github.com/google/yamlfmt/cmd/yamlfmt@latest"
install_if_missing "markdownfmt" "github.com/shurcooL/markdownfmt@latest"

# Install beads if not already installed
if ! command -v bd >/dev/null 2>&1; then
  echo "Installing beads..."
  curl -fsSL https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh | bash
fi

exit 0
