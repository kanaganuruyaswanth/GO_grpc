package main

import (
	"context"

	pb "github.com/kanaganuruyaswanth/Go_grpc/proto"
)

func (s *helloServer) SayHello(ctx context.Context, req *pb.Noparam) (*pb.HelloResponse, error) {
	return &pb.HelloResponse{
		Message: "Hello",
	}, nil
}
