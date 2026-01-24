# taskmaster-are-go

A Go web server with healthcheck endpoint.

## Requirements

- Go 1.21 or later

## Setup

Clone the repository:
```bash
git clone https://github.com/martndemus/taskmaster-are-go.git
cd taskmaster-are-go
```

## Running the Server

```bash
go run server.go
```

The server starts on port 8080.

## Endpoints

| Endpoint | Method | Response |
|----------|--------|----------|
| `/healthcheck` | GET | `200 OK` with body "OK" |

## Testing

Run all tests:
```bash
go test -v ./...
```

## Development

This project uses Test-Driven Development. See [CLAUDE.md](CLAUDE.md) for the TDD workflow.
