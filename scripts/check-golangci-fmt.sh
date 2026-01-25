#!/bin/bash

set -e

echo "Formatting Go files..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint fmt
    echo "golangci-lint fmt: OK"
else
    echo "Error: golangci-lint not installed"
    echo "Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
    exit 1
fi
