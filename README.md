# gRPC Hello World — Go

A minimal gRPC project to learn the basics: proto definition, code generation, server, and client.

---

## Concepts

### What is gRPC?
gRPC is a framework for calling functions on a remote server as if they were local. It uses:
- **Protobuf** (.proto files) to define the contract (what functions exist, what data they take/return)
- **HTTP/2** as the transport layer (faster than HTTP/1.1)
- **Binary encoding** (smaller payloads than JSON)

### Key Terms

| Term | Meaning |
|------|---------|
| `.proto` file | The contract — defines services and messages |
| `protoc` | The compiler that reads `.proto` and generates Go code |
| `service` | A collection of RPC methods (like a Go interface) |
| `rpc` | A single remote function call |
| `message` | A data structure (like a Go struct) |
| Server | Implements the service interface and listens for calls |
| Client | Connects to the server and calls remote functions |
| Stub | The auto-generated client code that handles networking for you |

### Project Flow

```
proto/hello/hello.proto       ← you write this (the contract)
        ↓
    protoc (code generator)
        ↓
gen/hello/hello.pb.go         ← generated message types
gen/hello/hello_grpc.pb.go    ← generated server interface + client stub
        ↓
server/main.go                ← you implement the server
client/main.go                ← you use the client stub to call the server
```

---

## Project Structure

```
grpc/
├── proto/
│   └── hello/
│       └── hello.proto        # service definition
├── gen/
│   └── hello/
│       ├── hello.pb.go        # generated: message types
│       └── hello_grpc.pb.go   # generated: server interface + client stub
├── server/
│   └── main.go                # gRPC server implementation
├── client/
│   └── main.go                # gRPC client
└── go.mod
```

---

## Setup

### Install tools

```bash
# protobuf compiler
brew install protobuf

# Go code generator plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# make sure GOPATH/bin is in your PATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Verify

```bash
protoc --version
protoc-gen-go --version
protoc-gen-go-grpc --version
```

### Install Go dependencies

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

```bash
# Terminal 1 — start the server
go run ./server

# Terminal 2 — run the client
go run ./client           # uses default name "World"
go run ./client Arnob     # pass a custom name
```

Expected output on the client:
```
2026/05/17 22:20:26 Response: Hello, Arnob!
```

---

## Build

```bash
go build ./...
```

---

## The Proto File Explained

```protobuf
syntax = "proto3";               // use proto version 3

package hello;                   // namespace for this proto

option go_package = "github.com/ArnobKumarSaha/grpc/gen/hello";  // Go import path for generated code

service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply);  // one RPC method
}

message HelloRequest {
  string name = 1;   // field number 1 (used in binary encoding, not array index)
}

message HelloReply {
  string message = 1;
}
```

---

## What the Generated Code Does

- `hello.pb.go` — defines `HelloRequest` and `HelloReply` as Go structs with serialization logic
- `hello_grpc.pb.go` — defines:
  - `GreeterServer` interface — your server must implement this
  - `GreeterClient` — the stub your client uses to make calls
  - `RegisterGreeterServer()` — registers your server implementation with the gRPC server

You never edit these files. Re-run `protoc` to regenerate them.

---

## Next Steps

- **Server-side streaming** — server sends a stream of responses
- **Client-side streaming** — client sends a stream of requests
- **Bidirectional streaming** — both sides stream simultaneously
- **Interceptors** — middleware for logging, auth, metrics
- **TLS** — secure the connection (replace `insecure.NewCredentials()`)
