package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	"github.com/goat-soup/go-grpc-test/routeguide"
	"github.com/goat-soup/go-grpc-test/server"
	"google.golang.org/grpc"
)

var port = flag.Int("port", 50051, "The server port")

func main() {
	flag.Parse()

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	routeguide.RegisterRouteGuideServer(grpcServer, server.NewServer())

	log.Printf("server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
