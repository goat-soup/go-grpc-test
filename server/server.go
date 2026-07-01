package server

import (
	"context"

	"github.com/goat-soup/go-grpc-test/routeguide"
	"google.golang.org/protobuf/proto"
)

type Server struct {
	routeguide.UnimplementedRouteGuideServer
	savedFeatures []*routeguide.Feature
}

func NewServer() *Server {
	return &Server{
		savedFeatures: []*routeguide.Feature{
			{
				Name:     "Statue of Liberty",
				Location: &routeguide.Point{Latitude: 409146138, Longitude: -746188906},
			},
			{
				Name:     "Empire State Building",
				Location: &routeguide.Point{Latitude: 407748440, Longitude: -739999438},
			},
		},
	}
}

func (s *Server) GetFeature(ctx context.Context, point *routeguide.Point) (*routeguide.Feature, error) {
	for _, feature := range s.savedFeatures {
		if proto.Equal(feature.Location, point) {
			return feature, nil
		}
	}
	return &routeguide.Feature{Location: point}, nil
}
