package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	pb "DistributedAI_Go/inference"
)

type server struct {
	pb.UnimplementedInferenceServiceServer
}

func (s *server) Predict(ctx context.Context, in *pb.InferenceRequest) (*pb.InferenceResponse, error) {
	log.Printf("Received inference request with %d data points", len(in.InputData))
	// Simulate AI model inference
	output := make([]float32, len(in.InputData))
	for i, val := range in.InputData {
		output[i] = val * 2.0 // Simple multiplication as dummy inference
	}
	return &pb.InferenceResponse{OutputData: output}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterInferenceServiceServer(s, &server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
