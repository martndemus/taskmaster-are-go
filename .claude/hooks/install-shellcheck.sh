#!/bin/bash

# Setup hook to install shellcheck via apt-get (no sudo)
# This is used in container/codespace environments where sudo isn't needed

# Check if shellcheck is already installed
if command -v shellcheck &> /dev/null; then
  echo "shellcheck is already installed"
  exit 0
fi

# Install shellcheck using apt-get (no sudo)
apt-get update -qq && apt-get install -y -qq shellcheck

if command -v shellcheck &> /dev/null; then
  echo "shellcheck installed successfully"
else
  echo "Failed to install shellcheck" >&2
  exit 1
fi

exit 0
