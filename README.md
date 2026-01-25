taskmaster-are-go
=================

A Go web server with healthcheck endpoint.

Requirements
------------

-	Go 1.21 or later

### Development Tools

For development, install the following Go-based formatters:

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/google/yamlfmt/cmd/yamlfmt@latest
go install github.com/shurcooL/markdownfmt@latest
```

Setup
-----

Clone the repository:

```bash
git clone https://github.com/martndemus/taskmaster-are-go.git
cd taskmaster-are-go
```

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

Run all tests:

```bash
go test -v ./...
```

Development
-----------

This project uses Test-Driven Development. See [CLAUDE.md](CLAUDE.md) for the TDD workflow.
