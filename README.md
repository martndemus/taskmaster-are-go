taskmaster-are-go
=================

A Go web server with healthcheck endpoint.

Requirements
------------

-	Go 1.21 or later

Setup
-----

Clone the repository and run the setup script:

```bash
git clone https://github.com/martndemus/taskmaster-are-go.git
cd taskmaster-are-go
bin/setup
```

The setup script will:

-	Verify Go is installed
-	Install development tools (golangci-lint, yamlfmt, markdownfmt, shellcheck)
-	Install the pre-commit hook

Running the Server
------------------

```bash
go run server.go
```

The server starts on port 8080.

Endpoints
---------

| Endpoint       | Method | Response                |
|----------------|--------|-------------------------|
| `/healthcheck` | GET    | `200 OK` with body "OK" |

Testing
-------

### Unit Tests

Run unit tests only:

```bash
go test -v ./...
```

### Integration Tests

Integration tests use the `integration` build tag and test the application with a real HTTP server. Run integration tests only:

```bash
go test -v -tags=integration ./integration/...
```

### All Tests

Run both unit and integration tests:

```bash
go test -v -tags=integration ./...
```

With race detection (recommended):

```bash
go test -v -race -tags=integration ./...
```

Development
-----------

This project uses Test-Driven Development. See [CLAUDE.md](.claude/CLAUDE.md) for the TDD workflow.

Documentation
-------------

Architecture decisions are recorded in [docs/ADL](docs/ADL) using Architecture Decision Records (ADRs). See [ADR-0000](docs/ADL/0000-architecture-decision-log.md) for details on the ADL format and conventions.
