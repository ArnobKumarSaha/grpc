# gRPC Concepts & Architecture

## What is gRPC?
gRPC is a framework for calling functions on a remote server as if they were local. It uses:
- **Protobuf** (.proto files) to define the contract (what functions exist, what data they take/return)
- **HTTP/2** as the transport layer (faster than HTTP/1.1)
- **Binary encoding** (smaller payloads than JSON)

## Key Terms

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

## Project Flow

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
