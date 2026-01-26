#!/bin/bash

set -e

echo "Running integration tests..."
go test -v -race -tags=integration ./...
echo "Integration tests: OK"
