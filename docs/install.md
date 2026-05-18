# Setup & Running

## Install tools

```bash
# protobuf compiler
brew install protobuf

# Go code generator plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

export PATH="$PATH:$(go env GOPATH)/bin"
```

## Verify

```bash
protoc --version
protoc-gen-go --version
protoc-gen-go-grpc --version
```

## Install Go dependencies

```bash
go get google.golang.org/grpc
go get google.golang.org/protobuf
go mod tidy
```

---

## Generate Code from Proto

Run this whenever you change `hello.proto`:

```bash
protoc \
  --go_out=gen --go_opt=paths=source_relative \
  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
  -I proto \
  proto/hello/hello.proto
```

| Flag | Meaning |
|------|---------|
| `--go_out=gen` | Output generated message code into `gen/` |
| `--go-grpc_out=gen` | Output generated gRPC service code into `gen/` |
| `paths=source_relative` | Preserve the directory structure from the proto file |
| `-I proto` | Tell protoc to look for `.proto` files in the `proto/` directory |

---

## Run

Both server and client read credentials from env vars. They must match.

```bash
# Terminal 1 — start the server
GRPC_USERNAME=admin GRPC_PASSWORD=secret go run ./server

# Terminal 2 — run the client
GRPC_USERNAME=admin GRPC_PASSWORD=secret go run ./client           # uses default name "World"
GRPC_USERNAME=admin GRPC_PASSWORD=secret go run ./client Arnob     # pass a custom name
```

Expected output:
```
2026/05/17 22:20:26 Response: Hello, Arnob!
```

If credentials are missing or wrong, the client gets:
```
rpc error: code = Unauthenticated desc = invalid auth: ...
```

## Build

```bash
go build ./...
```
