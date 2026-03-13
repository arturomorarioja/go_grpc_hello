package main

import (
    "context"
    "log"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    hello "example.com/greeter"
)

const port = "50051"
const address = "localhost:" + port

func main() {
    conn, err := grpc.Dial(
        address,
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        log.Fatalf("dial: %v", err)
    }
    defer conn.Close()

    client := hello.NewGreeterClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    resp, err := client.SayHello(ctx, &hello.HelloRequest{Name: "EK"})
    if err != nil {
        log.Fatalf("SayHello: %v", err)
    }

    log.Println("Server replied:", resp.GetMessage())
}