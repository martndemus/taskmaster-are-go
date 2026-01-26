#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Ensure Go bin is in PATH
# shellcheck source=lib/ensure-go-bin-path.sh
source "$SCRIPT_DIR/lib/ensure-go-bin-path.sh"

# Lazily install golangci-lint if not available
if ! command -v golangci-lint &> /dev/null; then
    "$SCRIPT_DIR/lib/install-go-tool.sh" golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.8.0
fi

echo "Running golangci-lint..."
golangci-lint run
echo "golangci-lint run: OK"
