# Unary RPC

A single request → single response. The simplest gRPC pattern.

---

## The Proto File

```protobuf
syntax = "proto3";

package hello;

option go_package = "github.com/ArnobKumarSaha/grpc/gen/hello";

service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply);
}

message HelloRequest {
  string name = 1;   // field number — used in binary encoding, not array index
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
│   ├── main.go                # gRPC server implementation
│   └── auth.go                # UnaryServerInterceptor (Basic auth)
├── client/
│   ├── main.go                # gRPC client
│   └── auth.go                # UnaryClientInterceptor (attaches credentials)
└── go.mod
```


