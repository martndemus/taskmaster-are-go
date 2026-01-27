#!/bin/bash

# PostToolUse hook for Write|Edit on .go files
# Runs golangci-lint fmt, then lint, then the corresponding tests
# Outputs feedback to Claude via JSON

set -o pipefail

# Read JSON input from stdin
INPUT=$(cat)

# Extract file_path from tool_input
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

# Exit early if no file path or not a .go file
if [ -z "$FILE_PATH" ]; then
    exit 0
fi

if [[ ! "$FILE_PATH" =~ \.go$ ]]; then
    exit 0
fi

# Get the project directory (where go.mod is)
if [ -n "$CLAUDE_PROJECT_DIR" ]; then
    PROJECT_DIR="$CLAUDE_PROJECT_DIR"
else
    PROJECT_DIR="$(pwd)"
fi

cd "$PROJECT_DIR" || exit 0

# Ensure Go bin is in PATH
SCRIPT_DIR="$PROJECT_DIR/scripts"
# shellcheck source=../../scripts/lib/ensure-go-bin-path.sh
source "$SCRIPT_DIR/lib/ensure-go-bin-path.sh" 2>/dev/null || true

# Lazily install golangci-lint if not available
if ! command -v golangci-lint &>/dev/null; then
    "$SCRIPT_DIR/lib/install-go-tool.sh" golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.8.0 2>/dev/null
fi

# Get the directory containing the file (for running lint and tests)
FILE_DIR=$(dirname "$FILE_PATH")
REL_DIR="${FILE_DIR#"$PROJECT_DIR/"}"

# For root-level files (like server.go), use "."
if [ "$REL_DIR" = "$FILE_DIR" ]; then
    # File is at project root
    LINT_TARGET="."
    TEST_TARGET="."
else
    LINT_TARGET="./$REL_DIR/..."
    TEST_TARGET="./$REL_DIR/..."
fi

# Track issues
ISSUES=""
HAS_LINT_ERRORS=false

# Step 1: Run golangci-lint fmt on the package
golangci-lint fmt "$LINT_TARGET" >/dev/null 2>&1 || true

# Step 2: Run golangci-lint run on the package
LINT_OUTPUT=$(golangci-lint run "$LINT_TARGET" 2>&1)
LINT_EXIT=$?

if [ $LINT_EXIT -ne 0 ]; then
    HAS_LINT_ERRORS=true
    ISSUES="Lint errors in $LINT_TARGET:\n$LINT_OUTPUT"
fi

# Step 3: Run the tests for the package
TEST_OUTPUT=$(go test -v -race -count=1 "$TEST_TARGET" 2>&1)
TEST_EXIT=$?

if [ $TEST_EXIT -eq 0 ]; then
    TEST_RESULT="Tests PASSED for $TEST_TARGET"
else
    TEST_RESULT="Tests FAILED for $TEST_TARGET:\n$TEST_OUTPUT"
fi

# Build the response
if [ "$HAS_LINT_ERRORS" = true ]; then
    # Lint failed - block and report to Claude
    REASON=$(printf "Go lint check failed:\n%s\n\n%s" "$ISSUES" "$TEST_RESULT")

    # Escape for JSON
    REASON_JSON=$(echo "$REASON" | jq -Rs .)

    cat <<EOF
{
  "decision": "block",
  "reason": $REASON_JSON
}
EOF
    exit 0
else
    # Lint passed - provide test feedback as additional context
    if [ $TEST_EXIT -eq 0 ]; then
        CONTEXT="Go checks passed: lint OK, $TEST_RESULT"
    else
        # Tests failed but lint passed - still block to notify
        REASON=$(printf "Go lint passed but tests failed:\n%s" "$TEST_RESULT")
        REASON_JSON=$(echo "$REASON" | jq -Rs .)

        cat <<EOF
{
  "decision": "block",
  "reason": $REASON_JSON
}
EOF
        exit 0
    fi

    # Everything passed - provide context
    CONTEXT_JSON=$(echo "$CONTEXT" | jq -Rs .)

    cat <<EOF
{
  "hookSpecificOutput": {
    "hookEventName": "PostToolUse",
    "additionalContext": $CONTEXT_JSON
  }
}
EOF
    exit 0
fi
