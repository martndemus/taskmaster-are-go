#!/bin/bash

set -e

echo "Running shellcheck..."
if command -v shellcheck &> /dev/null; then
    find . -name "*.sh" -not -path "./.git/*" -exec shellcheck {} +
    shellcheck scripts/pre-commit
    echo "shellcheck: OK"
else
    echo "Error: shellcheck not installed"
    echo "Install with: apt install shellcheck (or brew install shellcheck on macOS)"
    exit 1
fi
