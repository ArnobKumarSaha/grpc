package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func UnaryClientInterceptor() (grpc.UnaryClientInterceptor, error) {
	username := os.Getenv("GRPC_USERNAME")
	password := os.Getenv("GRPC_PASSWORD")
	if username == "" || password == "" {
		return nil, fmt.Errorf("GRPC_USERNAME and GRPC_PASSWORD must be set")
	}
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		return invoker(attachCredentials(ctx, username, password), method, req, reply, cc, opts...)
	}, nil
}

func attachCredentials(ctx context.Context, username, password string) context.Context {
	encoded := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Basic "+encoded)
}
