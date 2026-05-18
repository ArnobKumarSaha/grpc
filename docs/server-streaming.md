# Server-Side Streaming

One request from the client → multiple responses streamed back from the server. The server calls `Send()` in a loop; the client calls `Recv()` until `io.EOF`.

---

## Proto

```protobuf
rpc SayHelloStream (HelloRequest) returns (stream HelloReply);
```

The only difference from unary: `stream` before the return type. The request message stays the same.

---

## Server handler (`server/main.go`)

```go
func (s *server) SayHelloStream(req *pb.HelloRequest, stream grpc.ServerStreamingServer[pb.HelloReply]) error {
    for i := range 5 {
        if err := stream.Send(&pb.HelloReply{Message: fmt.Sprintf("Hello, %s! (%d)", req.Name, i+1)}); err != nil {
            return err
        }
        time.Sleep(500 * time.Millisecond)
    }
    return nil
}
```

- The signature has no `context.Context` — use `stream.Context()` if you need it.
- Return `nil` to signal the stream is done (client gets `io.EOF`).
- Return an error to abort — the client gets a gRPC status error instead of `io.EOF`.
- Always check the error from `Send()` — the client may have disconnected.

---

## Client call (`client/main.go`)

```go
stream, err := c.SayHelloStream(ctx, &pb.HelloRequest{Name: name})
if err != nil {
    log.Fatalf("SayHelloStream: %v", err)
}
for {
    msg, err := stream.Recv()
    if err == io.EOF {
        break
    }
    if err != nil {
        log.Fatalf("stream.Recv: %v", err)
    }
    log.Printf("Stream response: %s", msg.Message)
}
```

`io.EOF` is the normal end-of-stream signal, not an error. Any other error is a real failure.

---

## Stream interceptors

Unary interceptors don't apply to streaming RPCs. You need a separate `StreamServerInterceptor`.

### Server side (`server/auth.go`)

```go
func StreamServerInterceptor() grpc.StreamServerInterceptor {
    expectedUser := os.Getenv("GRPC_USERNAME")
    expectedPassword := os.Getenv("GRPC_PASSWORD")

    return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
        if err := authorize(ss.Context(), expectedUser, expectedPassword); err != nil {
            return status.Errorf(codes.Unauthenticated, "invalid auth: %v", err)
        }
        return handler(srv, ss)
    }
}
```

Auth runs once when the stream is opened — before any messages are exchanged. The shared `authorize()` helper is reused from the unary interceptor.

Wired in with:
```go
grpc.NewServer(
    grpc.ChainUnaryInterceptor(...),
    grpc.ChainStreamInterceptor(
        StreamServerInterceptor(),
        grpc_prometheus.StreamServerInterceptor,
    ),
)
```

---

## Generated types

| Symbol | What it is |
|---|---|
| `grpc.ServerStreamingServer[T]` | Server-side handle; has `Send(*T)` and `Context()` |
| `grpc.ServerStreamingClient[T]` | Client-side handle; has `Recv() (*T, error)` |
| `Greeter_SayHelloStreamServer` | Type alias for `grpc.ServerStreamingServer[HelloReply]` |
| `Greeter_SayHelloStreamClient` | Type alias for `grpc.ServerStreamingClient[HelloReply]` |

Both aliases are defined in `gen/hello/hello_grpc.pb.go`. Use either form — they're the same type.

---

## Unary vs server streaming

| | Unary | Server streaming |
|---|---|---|
| Proto | `returns (Reply)` | `returns (stream Reply)` |
| Server sends | one return value | multiple `stream.Send()` calls |
| Client receives | one value | `Recv()` loop until `io.EOF` |
| Interceptor type | `UnaryServerInterceptor` | `StreamServerInterceptor` |
| Auth runs | per call | once at stream open |
