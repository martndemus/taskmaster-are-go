#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Ensure Go bin is in PATH
# shellcheck source=lib/ensure-go-bin-path.sh
source "$SCRIPT_DIR/lib/ensure-go-bin-path.sh"

# Lazily install yamlfmt if not available
if ! command -v yamlfmt &> /dev/null; then
    "$SCRIPT_DIR/lib/install-go-tool.sh" yamlfmt github.com/google/yamlfmt/cmd/yamlfmt@latest
fi

echo "Formatting YAML files..."
yamlfmt .
echo "yamlfmt: OK"
