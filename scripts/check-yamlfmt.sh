#!/bin/bash

set -e

echo "Formatting YAML files..."
if command -v yamlfmt &> /dev/null; then
    yamlfmt .
    echo "yamlfmt: OK"
else
    echo "Error: yamlfmt not installed"
    echo "Install with: go install github.com/google/yamlfmt/cmd/yamlfmt@latest"
    exit 1
fi
