package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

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

func authorize(ctx context.Context, expectedUser, expectedPass string) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return fmt.Errorf("missing metadata")
	}
	authHeader := md["authorization"]
	if len(authHeader) == 0 {
		return fmt.Errorf("missing authorization header")
	}
	parts := strings.SplitN(authHeader[0], " ", 2)
	if len(parts) != 2 || parts[0] != "Basic" {
		return fmt.Errorf("invalid authorization header format")
	}
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("invalid base64: %w", err)
	}
	pair := strings.SplitN(string(decoded), ":", 2)
	if len(pair) != 2 || pair[0] != expectedUser || pair[1] != expectedPass {
		return fmt.Errorf("invalid credentials")
	}
	return nil
}
