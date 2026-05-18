# Interceptors

Interceptors are middleware for gRPC — they run before (and after) every RPC handler, without you touching the handler itself.

**Unary interceptor** — wraps single request/response calls (what we use here).
**Stream interceptor** — wraps streaming calls. See [server-streaming.md](server-streaming.md) for the stream auth interceptor.

---

## How it fits in the call flow

```
Client call
  → UnaryClientInterceptor  (attaches auth header)
    → network
      → UnaryServerInterceptor  (validates auth header)
        → SayHello handler       (only reached if auth passes)
          → response back
```

If the server interceptor rejects the call, the handler never runs.

---

## What we implemented: Basic Auth

The simplest auth scheme — `username:password` encoded as Base64, sent in every request as an `authorization` metadata header (same concept as HTTP Basic Auth).

### Server side (`server/auth.go`)

```go
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
    expectedUser := os.Getenv("GRPC_USERNAME")
    expectedPassword := os.Getenv("GRPC_PASSWORD")

    return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
        if err := authorize(ctx, expectedUser, expectedPassword); err != nil {
            return nil, status.Errorf(codes.Unauthenticated, "invalid auth: %v", err)
        }
        return handler(ctx, req)
    }
}
```

Wired into the server with:
```go
grpc.NewServer(grpc.UnaryInterceptor(UnaryServerInterceptor()))
```

### Client side (`client/auth.go`)

```go
func UnaryClientInterceptor() (grpc.UnaryClientInterceptor, error) {
    // reads GRPC_USERNAME / GRPC_PASSWORD from env
    return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
        return invoker(attachCredentials(ctx, username, password), method, req, reply, cc, opts...)
    }, nil
}
```

Wired into the client with:
```go
grpc.NewClient(addr, grpc.WithUnaryInterceptor(interceptor))
```

---

## Why two separate auth files?

`server/` and `client/` are both `package main` — separate binaries. Go can't share code between `package main` packages without an importable package. Each binary has its own auth file with its own role:

| File | Role |
|---|---|
| `server/auth.go` | Reads and validates the incoming `authorization` header |
| `client/auth.go` | Encodes credentials and attaches them to every outgoing call |

---

## Other uses for interceptors

The same pattern works for logging, metrics, rate limiting, request tracing, etc. — anything that applies to all RPCs without touching individual handlers.
