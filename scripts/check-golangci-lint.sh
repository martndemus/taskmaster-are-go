#!/bin/bash

set -e

echo "Running golangci-lint..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run
    echo "golangci-lint run: OK"
else
    echo "Error: golangci-lint not installed"
    echo "Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
    exit 1
fi
