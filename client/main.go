package main

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	pb "github.com/ArnobKumarSaha/grpc/gen/hello"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	name := "World"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	authInterceptor, err := UnaryClientInterceptor()
	if err != nil {
		log.Fatalf("auth: %v", err)
	}

	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(authInterceptor),
	)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close()

	c := pb.NewGreeterClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("SayHello: %v", err)
	}
	log.Printf("Unary response: %s", resp.Message)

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
}
