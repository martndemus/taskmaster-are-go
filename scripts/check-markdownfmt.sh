#!/bin/bash

set -e

echo "Formatting Markdown files..."
if command -v markdownfmt &> /dev/null; then
    find . -name "*.md" -not -path "./.git/*" -exec markdownfmt -w {} \;
    echo "markdownfmt: OK"
else
    echo "Error: markdownfmt not installed"
    echo "Install with: go install github.com/shurcooL/markdownfmt@latest"
    exit 1
fi
