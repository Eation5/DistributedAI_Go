package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	pb "DistributedAI_Go/inference"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewInferenceServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Prepare dummy input data
	inputData := []float32{1.0, 2.0, 3.0, 4.0, 5.0}
	req := &pb.InferenceRequest{InputData: inputData}

	r, err := c.Predict(ctx, req)
	if err != nil {
		log.Fatalf("could not predict: %v", err)
	}
	log.Printf("Inference Result: %v", r.OutputData)
}
