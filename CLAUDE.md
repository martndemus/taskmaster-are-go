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
-	**shellcheck**: Lints shell scripts for common issues
-	**golangci-lint fmt**: Automatically formats all Go files
-	**golangci-lint run**: Runs linting checks
-	**yamlfmt**: Automatically formats all YAML files
-	**markdownfmt**: Automatically formats all Markdown files
-	**git add -u**: Stages formatting changes
-	**tests**: Runs the full test suite with race detection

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
-	beads (bd) - issue tracking

### Installation

The pre-commit hook is automatically installed by `bin/setup` or when starting a Claude Code session (via `.claude/settings.json` SessionStart hook).

### Go Tools PATH Setup

The script `scripts/ensure-go-bin-path.sh` provides centralized Go bin path management:

-	Checks if `$GOPATH/bin` is already in PATH
-	Adds it only if needed (avoids duplicates)
-	Can be sourced by shell scripts or called with `--export` for env files

This script is used by:

-	`bin/setup` - Main setup script for development environment
-	`.claude/hooks/setup-env.sh` - Adds Go bin to Claude Code environment
-	`.claude/hooks/install-tools.sh` - Ensures PATH is set before checking for tools
-	`scripts/pre-commit` - Ensures Go tools are available during commit

### Shellcheck Auto-Installation

A SessionStart hook (`.claude/hooks/install-shellcheck.sh`) automatically installs shellcheck via apt-get on session startup. This runs without sudo, intended for container/codespace environments where the user has direct package management access.

To install manually:

```bash
cp scripts/pre-commit .git/hooks/pre-commit
chmod +x .git/hooks/pre-commit
```

### Running manually

```bash
./scripts/pre-commit
```

Beads Issue Tracking
--------------------

This project uses [beads](https://github.com/steveyegge/beads) for issue tracking and AI assistant integration. Run `bd onboard` to get started.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --status in_progress  # Claim work
bd close <id>         # Complete work
bd sync               # Sync with git
```

### Commands

-	`bd list` - List issues
-	`bd new` - Create a new issue
-	`bd show <id>` - Show issue details
-	`bd close <id>` - Close an issue
-	`bd doctor` - Check beads health

### Git Hooks

Beads installs git hooks that chain with the existing pre-commit hook:

-	**pre-commit**: Syncs beads state before commit
-	**pre-push**: Ensures beads state is synchronized
-	**prepare-commit-msg**: Can add issue references to commits
-	**post-merge/post-checkout**: Updates beads state after git operations

### Configuration

-	Database: `.beads/beads.db` (SQLite)
-	Config: `.beads/config.yaml`
-	Issue prefix: `taskmaster-are-go`

### Landing the Plane (Session Completion)

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until `git push` succeeds.

**MANDATORY WORKFLOW:**

1.	**File issues for remaining work** - Create issues for anything that needs follow-up
2.	**Run quality gates** (if code changed) - Tests, linters, builds
3.	**Update issue status** - Close finished work, update in-progress items
4.	**PUSH TO REMOTE** - This is MANDATORY:

	```bash
	git pull --rebase
	bd sync
	git push
	git status  # MUST show "up to date with origin"
	```

5.	**Clean up** - Clear stashes, prune remote branches

6.	**Verify** - All changes committed AND pushed

7.	**Hand off** - Provide context for next session

**CRITICAL RULES:**

-	Work is NOT complete until `git push` succeeds
-	NEVER stop before pushing - that leaves work stranded locally
-	NEVER say "ready to push when you are" - YOU must push
-	If push fails, resolve and retry until it succeeds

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
