# NOTAM Explorer

A skeleton Go web application using **Templ** (type-safe HTML) + **HTMX** that runs in **AWS Lambda**. All assets are compiled into a single binary.

## Features

- Server-rendered UI with HTMX for dynamic interactions (no heavy frontend framework)
- Templ components for layout and pages
- Works locally (`go run`) and in Lambda (via SAM or Function URL)
- Unit tests with `httptest`
- AWS SAM for local API + deployment
- Playwright E2E tests (real browser)
- All static files (CSS, future JS) served via `go:embed` or static middleware

## Quick Start

```bash
# 1. Generate templ files
make generate

# 2. Run locally
go run ./cmd/server

# 3. Or use SAM
make sam-local
# Open http://localhost:8080

# 4. Run tests
make test
make playwright   # (requires npm install in tests/)
```

## Project Structure

```
├── cmd/server/main.go           # Lambda + local entrypoint
├── internal/
│   ├── handlers/                # Echo handlers + HTMX endpoints
│   ├── templates/               # .templ components (compiled to Go)
│   └── static/embed.go          # go:embed for public/ and templates
├── public/
│   └── styles.css
├── template.yaml                # AWS SAM configuration
├── tests/
│   ├── e2e.spec.ts              # Playwright E2E tests
│   └── playwright.config.ts
├── Makefile
└── go.mod
```

## Embedding Assets

All HTMX, CSS, and future JS can be fully embedded using `//go:embed` (see `internal/static/embed.go`). The current setup uses a CDN for HTMX + static file serving for simplicity during development.

## Testing

- **Unit**: `go test ./...` — tests handlers and Templ rendering
- **Local SAM**: `sam local start-api`
- **E2E**: Playwright (tests real HTMX interactions in Chromium)

## Deployment

```bash
make build
sam deploy --guided
```

**Note**: For production Lambda + API Gateway, add the official `aws-lambda-go-api-proxy` adapter to `main.go` for full request/response translation.

---

Initial skeleton created 2026-08-16. Extend `data/` parsing, add real NOTAM logic, or replace Echo with stdlib `net/http` as needed.
