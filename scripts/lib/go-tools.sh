#!/bin/bash

# Centralized list of Go tools for installation
# Usage: source scripts/lib/go-tools.sh
#
# This file defines the GO_TOOLS array containing tool definitions.
# Each entry is: "tool_name|install_path"
#
# Example usage:
#   source scripts/lib/go-tools.sh
#   for tool_entry in "${GO_TOOLS[@]}"; do
#     IFS='|' read -r name path <<< "$tool_entry"
#     install-go-tool.sh "$name" "$path"
#   done

# shellcheck disable=SC2034 # GO_TOOLS is used by scripts that source this file
GO_TOOLS=(
  "golangci-lint|github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
  "yamlfmt|github.com/google/yamlfmt/cmd/yamlfmt@latest"
  "markdownfmt|github.com/shurcooL/markdownfmt@latest"
)
