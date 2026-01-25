#!/bin/bash

set -e

echo "Running tests..."
go test -v -race ./...
echo "Tests: OK"
