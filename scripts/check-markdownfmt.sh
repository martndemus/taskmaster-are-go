#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Ensure Go bin is in PATH
# shellcheck source=lib/ensure-go-bin-path.sh
source "$SCRIPT_DIR/lib/ensure-go-bin-path.sh"

# Lazily install markdownfmt if not available
if ! command -v markdownfmt &> /dev/null; then
    "$SCRIPT_DIR/lib/install-go-tool.sh" markdownfmt github.com/shurcooL/markdownfmt@latest
fi

echo "Formatting Markdown files..."
find . -name "*.md" -not -path "./.git/*" -not -path "./.claude/docs/*" -exec markdownfmt -w {} \;
echo "markdownfmt: OK"
