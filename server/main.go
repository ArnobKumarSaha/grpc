package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "github.com/ArnobKumarSaha/grpc/gen/hello"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(_ context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: fmt.Sprintf("Hello, %s!", req.Name)}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	s := grpc.NewServer(grpc.ChainUnaryInterceptor(
		UnaryServerInterceptor(),
		grpc_prometheus.UnaryServerInterceptor,
	))
	pb.RegisterGreeterServer(s, &server{})
	grpc_prometheus.Register(s)
	go startMetricsServer()
	log.Println("server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
