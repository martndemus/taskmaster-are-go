#!/bin/bash

set -e

echo "Running shellcheck..."
if command -v shellcheck &> /dev/null; then
    find . -name "*.sh" -not -path "./.git/*" -exec shellcheck -x {} +
    # Run pre-commit from scripts/git-hooks dir so shellcheck can resolve source-path=SCRIPTDIR
    (cd scripts/git-hooks && shellcheck -x pre-commit)
    # Also check hooks directory if it exists
    if [ -d ".claude/hooks" ]; then
        find .claude/hooks -name "*.sh" -exec shellcheck -x {} +
    fi
    echo "shellcheck: OK"
else
    echo "Error: shellcheck not installed"
    echo "Install with: apt install shellcheck (or brew install shellcheck on macOS)"
    exit 1
fi
