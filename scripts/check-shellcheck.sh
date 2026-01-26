#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Lazily install shellcheck if not available
if ! command -v shellcheck &> /dev/null; then
    echo "shellcheck not found, installing..."
    "$SCRIPT_DIR/lib/install-shellcheck.sh"
fi

echo "Running shellcheck..."
find . -name "*.sh" -not -path "./.git/*" -exec shellcheck -x {} +
# Run pre-commit from scripts/git-hooks dir so shellcheck can resolve source-path=SCRIPTDIR
(cd scripts/git-hooks && shellcheck -x pre-commit)
# Also check hooks directory if it exists
if [ -d ".claude/hooks" ]; then
    find .claude/hooks -name "*.sh" -exec shellcheck -x {} +
fi
echo "shellcheck: OK"
