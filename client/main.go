package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/goat-soup/go-grpc-test/routeguide"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var serverAddr = flag.String("addr", "localhost:50051", "The server address")

func main() {
	flag.Parse()

	conn, err := grpc.NewClient(
		*serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := routeguide.NewRouteGuideClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	point := &routeguide.Point{Latitude: 409146138, Longitude: -746188906}
	log.Printf("Getting feature for point (%d, %d)", point.Latitude, point.Longitude)

	feature, err := client.GetFeature(ctx, point)
	if err != nil {
		log.Fatalf("GetFeature failed: %v", err)
	}

	log.Printf("Feature: name=%q location=(%d, %d)", feature.Name, feature.Location.Latitude, feature.Location.Longitude)
}
