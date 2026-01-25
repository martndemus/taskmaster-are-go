#!/bin/bash

# Ensures Go bin directory is in PATH
# Usage:
#   source scripts/ensure-go-bin-path.sh    # Add to current shell PATH
#   scripts/ensure-go-bin-path.sh --export  # Output export statement (for env files)

get_go_bin_path() {
  local gopath
  gopath=$(go env GOPATH 2>/dev/null || echo "$HOME/go")
  echo "$gopath/bin"
}

is_in_path() {
  local dir="$1"
  case ":$PATH:" in
    *":$dir:"*) return 0 ;;
    *) return 1 ;;
  esac
}

add_go_bin_to_path() {
  local go_bin
  go_bin=$(get_go_bin_path)

  if ! is_in_path "$go_bin"; then
    export PATH="$PATH:$go_bin"
  fi
}

# If called with --export, output the export statement
if [ "$1" = "--export" ]; then
  go_bin=$(get_go_bin_path)
  if ! is_in_path "$go_bin"; then
    echo "export PATH=\"\$PATH:$go_bin\""
  fi
  exit 0
fi

# If sourced, add to PATH directly
add_go_bin_to_path
