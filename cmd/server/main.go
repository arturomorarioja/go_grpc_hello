package main

import (
    "context"
    "log"
    "net"

    "google.golang.org/grpc"
    hello "example.com/greeter"
)

const port = "50051"
const address = ":" + port

type greeterServer struct {
    hello.UnimplementedGreeterServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *hello.HelloRequest) (*hello.HelloReply, error) {
    msg := "Hello, " + req.GetName()
    return &hello.HelloReply{Message: msg}, nil
}

func main() {
    lis, err := net.Listen("tcp", address)
    if err != nil {
        log.Fatalf("listen: %v", err)
    }

    srv := grpc.NewServer()
    hello.RegisterGreeterServer(srv, &greeterServer{})

    log.Println("gRPC server listening on", address)
    if err := srv.Serve(lis); err != nil {
        log.Fatalf("serve: %v", err)
    }
}