#!/bin/bash

# SessionStart hook to install required Go tools if not present

# Install Go tools using shared script (quiet mode for hooks)
"$CLAUDE_PROJECT_DIR/scripts/lib/install-go-tool.sh" "golangci-lint" "github.com/golangci/golangci-lint/cmd/golangci-lint@latest" --quiet
"$CLAUDE_PROJECT_DIR/scripts/lib/install-go-tool.sh" "yamlfmt" "github.com/google/yamlfmt/cmd/yamlfmt@latest" --quiet
"$CLAUDE_PROJECT_DIR/scripts/lib/install-go-tool.sh" "markdownfmt" "github.com/shurcooL/markdownfmt@latest" --quiet

exit 0
