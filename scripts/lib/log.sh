#!/bin/bash

# Shared logging utilities for shell scripts
# Usage: source scripts/lib/log.sh
#
# Set LOG_QUIET=true before sourcing to suppress log output
# Example:
#   LOG_QUIET=true
#   source scripts/lib/log.sh
#   log "This won't be printed"

# Default to non-quiet mode
LOG_QUIET="${LOG_QUIET:-false}"

# Log message to stdout unless quiet mode is enabled
log() {
  if [ "$LOG_QUIET" != "true" ]; then
    echo "$@"
  fi
}

# Log error message to stderr (always shown, even in quiet mode)
log_error() {
  echo "$@" >&2
}
