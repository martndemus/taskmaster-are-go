CLAUDE.md
=========

Project Status
--------------

This is a Go web server project with a healthcheck endpoint. The server responds to `/healthcheck` with a `200 OK` status and "OK" body.

### Current Features

-	`/healthcheck` endpoint returning 200 OK

### Tech Stack

-	Go (net/http standard library)
-	No external dependencies

Handlers File Layout
--------------------

Handlers live in `internal/app/handlers/<name>/` with each handler in its own package. Each package exports a `Handler` function and includes tests. Routes are registered in `internal/app/router.go`.

TDD Workflow
------------

This project follows strict Test-Driven Development:

1.	**Red**: Write a failing test first
2.	**Green**: Write minimal code to make the test pass
3.	**Refactor**: Clean up while keeping tests green

### Running Tests

```bash
go test -v ./...
```

With race detection:

```bash
go test -v -race ./...
```

### Adding New Features

1.	Write a test in `server_test.go` that fails
2.	Run `go test` to confirm failure
3.	Implement minimal code in `server.go`
4.	Run `go test` to confirm success
5.	Refactor if needed

Pre-commit Hook
---------------

This project includes a pre-commit hook that runs before each commit to ensure code quality.

### What it does

-	**Stashes unstaged/untracked files**: Before running checks, any unstaged changes and untracked files are stashed to ensure only staged changes are validated. The stash is automatically restored after checks complete (even on failure).
-	**Formatters** (run first):
	-	**golangci-lint fmt**: Automatically formats all Go files
	-	**yamlfmt**: Automatically formats all YAML files
	-	**markdownfmt**: Automatically formats all Markdown files
-	**git add -u**: Stages formatting changes
-	**Linters** (run after formatting is staged):
	-	**shellcheck**: Lints shell scripts for common issues
	-	**golangci-lint run**: Runs linting checks
-	**Unit tests**: Runs the unit test suite with race detection

### Required Tools

Run the setup script to install all required tools:

```bash
bin/setup
```

This installs:

-	golangci-lint
-	yamlfmt
-	markdownfmt
-	shellcheck

### Installation

The pre-commit hook is automatically installed by `bin/setup` or when starting a Claude Code session (via `.claude/settings.json` SessionStart hook).

### Go Tools Configuration

The `.go-tools` file in the project root lists Go tools to install (one per line):

```
github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.8.0
github.com/google/yamlfmt/cmd/yamlfmt@latest
github.com/shurcooL/markdownfmt@latest
```

Run `scripts/install-go-tools.sh` to install all tools, or `scripts/install-go-tools.sh --quiet` for silent mode.

Tools are also lazily installed by the `scripts/check-*.sh` scripts when they are not available.

### Shared Library Scripts

The `scripts/lib/` directory contains reusable shell script utilities:

-	`ensure-go-bin-path.sh` - Centralized Go bin PATH management
-	`install-go-tool.sh` - Reusable Go tool installer
-	`install-shellcheck.sh` - Cross-platform shellcheck installer
-	`log.sh` - Shared logging utilities with quiet mode support

### Go Tools PATH Setup

The script `scripts/lib/ensure-go-bin-path.sh` provides centralized Go bin path management:

-	Checks if `$GOPATH/bin` is already in PATH
-	Adds it only if needed (avoids duplicates)
-	Can be sourced by shell scripts or called with `--export` for env files

This script is used by:

-	`bin/setup` - Main setup script for development environment
-	`.claude/hooks/setup-env.sh` - Adds Go bin to Claude Code environment
-	`.claude/hooks/go-lint-hook.sh` - Go lint/test hook for Claude Code
-	`scripts/lib/install-go-tool.sh` - Ensures PATH is set before installing tools
-	`scripts/git-hooks/pre-commit` - Ensures Go tools are available during commit

To install manually:

```bash
ln -sf ../../scripts/git-hooks/pre-commit .git/hooks/pre-commit
```

### Running manually

```bash
./scripts/git-hooks/pre-commit
```

Go Lint Hook (Claude Code)
--------------------------

This project includes a Claude Code PostToolUse hook that automatically runs on `.go` file changes.

### What it does

When Claude writes or edits a `.go` file, the hook automatically:

1.	**Formats**: Runs `golangci-lint fmt` on the package
2.	**Lints**: Runs `golangci-lint run` on the package
3.	**Tests**: Runs `go test -v -race` on the package

### Feedback to Claude

-	**Lint failures**: Claude receives the lint errors and is prompted to fix them
-	**Test failures**: Claude receives the test output and is prompted to fix them
-	**All passed**: Claude receives a short confirmation message

### Configuration

The hook is configured in `.claude/settings.json` under `PostToolUse` and implemented in `.claude/hooks/go-lint-hook.sh`.

Landing the Plane (Session Completion)
--------------------------------------

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until `git push` succeeds.

**MANDATORY WORKFLOW:**

1.	**Run quality gates** (if code changed) - Tests, linters, builds
2.	**PUSH TO REMOTE** - This is MANDATORY:

	```bash
	git pull --rebase
	git push
	git status  # MUST show "up to date with origin"
	```

3.	**Clean up** - Clear stashes, prune remote branches

4.	**Verify** - All changes committed AND pushed

5.	**Hand off** - Provide context for next session

**CRITICAL RULES:**

-	Work is NOT complete until `git push` succeeds
-	NEVER stop before pushing - that leaves work stranded locally
-	NEVER say "ready to push when you are" - YOU must push
-	If push fails, resolve and retry until it succeeds

Architecture Decision Log
-------------------------

Architectural decisions are documented in `docs/ADL` using Architecture Decision Records (ADRs).

-	ADRs are numbered sequentially (`0000-`, `0001-`, etc.)
-	ADRs are **immutable** - only minor corrections or dated addendums are allowed
-	See [ADR-0000](../docs/ADL/0000-architecture-decision-log.md) for the full ADL policy

When making significant architectural decisions, create a new ADR to document the context, decision, and consequences.

Documentation Directive
-----------------------

Always ensure CLAUDE.md and README.md are updated when:

-	Adding new features or endpoints
-	Changing project structure
-	Modifying build/run instructions
-	Updating dependencies

Dependency Version Directive
----------------------------

When installing or adding dependencies:

-	**Never install versions from memory** - LLM knowledge of version numbers is almost always outdated
-	Always look up the latest version using official sources (package registry, documentation, or web search) before specifying a version
-	Prefer letting the package manager resolve the latest version automatically when possible (e.g., `go get package` without a version, `npm install package` without a version)
-	For Go specifically: use `go get package@latest` to ensure the latest version is fetched
