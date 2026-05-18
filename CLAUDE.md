# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
go build ./...
GRPC_USERNAME=user GRPC_PASSWORD=pass go run ./server/...
GRPC_USERNAME=user GRPC_PASSWORD=pass go run ./client/... [name]

# After editing proto/hello/hello.proto
protoc -I proto --go_out=gen --go-grpc_out=gen \
  --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative \
  proto/hello/hello.proto
```

## Architecture

- `proto/hello/hello.proto` → `gen/hello/` (never edit gen/ by hand)
- `server/auth.go`: shared `authorize()` helper used by both `UnaryServerInterceptor` and `StreamServerInterceptor`
- `client/auth.go`: `attachCredentials()` used by `UnaryClientInterceptor`; reuse for future stream client interceptors
- Auth runs first in interceptor chain, then Prometheus; metrics on `:9090/metrics`
- Credentials via `GRPC_USERNAME` / `GRPC_PASSWORD` env vars; format: `authorization: Basic <base64(user:pass)>`

## Workflow

After implementing any new feature:
1. Update the **Architecture** section above to reflect the change
2. Create or update a doc in `docs/` covering the concept (e.g., `docs/server-streaming.md`)


