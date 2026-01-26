#!/bin/bash

# Reusable script to install shellcheck
# Usage: scripts/install-shellcheck.sh [--quiet] [--no-sudo]
#
# Options:
#   --quiet    Suppress success messages
#   --no-sudo  Skip sudo attempts (for containers)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

no_sudo=""

for arg in "$@"; do
  case "$arg" in
    --quiet) LOG_QUIET="true" ;;
    --no-sudo) no_sudo="true" ;;
  esac
done

# shellcheck source=log.sh
source "$SCRIPT_DIR/log.sh"

if command -v shellcheck &> /dev/null; then
  log "✓ shellcheck is already installed"
  exit 0
fi

log "Installing shellcheck..."

# Try apt-get without sudo first (for containers)
if command -v apt-get &> /dev/null; then
  if apt-get update -qq 2>/dev/null && apt-get install -y -qq shellcheck 2>/dev/null; then
    log "✓ shellcheck installed successfully via apt-get"
    exit 0
  fi
  # Try with sudo if allowed and without didn't work
  if [ "$no_sudo" != "true" ]; then
    if sudo apt-get update -qq 2>/dev/null && sudo apt-get install -y -qq shellcheck 2>/dev/null; then
      log "✓ shellcheck installed successfully via apt-get (sudo)"
      exit 0
    fi
  fi
fi

# Try brew (for macOS)
if command -v brew &> /dev/null; then
  if brew install shellcheck 2>/dev/null; then
    log "✓ shellcheck installed successfully via Homebrew"
    exit 0
  fi
fi

log_error "Error: Could not install shellcheck automatically."
log_error ""
log_error "Please install shellcheck manually:"
log_error "  macOS: brew install shellcheck"
log_error "  Ubuntu/Debian: sudo apt-get install shellcheck"
log_error ""
exit 1
