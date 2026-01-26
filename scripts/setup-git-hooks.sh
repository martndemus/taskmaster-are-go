#!/bin/bash

# Sets up git hooks by creating symlinks to scripts in the repository
# Usage: scripts/setup-git-hooks.sh

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# Install pre-commit hook as symlink
ln -sf ../../scripts/git-hooks/pre-commit "$PROJECT_DIR/.git/hooks/pre-commit"
echo "✓ Pre-commit hook installed"
