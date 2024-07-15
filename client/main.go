package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	pb "DistributedAI_Go/inference"
)

// float32ToBytes converts a float32 to a byte slice.
func float32ToBytes(f float32) []byte {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.LittleEndian, f)
	if err != nil {
		log.Printf("Error converting float32 to bytes: %v", err)
		return nil
	}
	return buf.Bytes()
}

// bytesToFloat32 converts a byte slice to a float32.
func bytesToFloat32(b []byte) float32 {
	buf := bytes.NewReader(b)
	var f float32
	err := binary.Read(buf, binary.LittleEndian, &f)
	if err != nil {
		log.Printf("Error converting bytes to float32: %v", err)
		return 0.0
	}
	return f
}

// int32ToBytes converts an int32 to a byte slice.
func int32ToBytes(i int32) []byte {
	buf := new(bytes.Buffer)
	err := binary.Write(buf, binary.LittleEndian, i)
	if err != nil {
		log.Printf("Error converting int32 to bytes: %v", err)
		return nil
	}
	return buf.Bytes()
}

// bytesToInt32 converts a byte slice to an int32.
func bytesToInt32(b []byte) int32 {
	buf := bytes.NewReader(b)
	var i int32
	err := binary.Read(buf, binary.LittleEndian, &i)
	if err != nil {
		log.Printf("Error converting bytes to int32: %v", err)
		return 0
	}
	return i
}

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()
	c := pb.NewInferenceServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Prepare input tensors
	floatInputData := []float32{1.0, 2.0, 3.0, 4.0, 5.0}
	floatInputBytes := new(bytes.Buffer)
	binary.Write(floatInputBytes, binary.LittleEndian, floatInputData)
	floatTensor := &pb.Tensor{
		Dtype: pb.Tensor_DT_FLOAT,
		Shape: []int32{1, 5},
		Data:  &pb.Tensor_RawData{RawData: floatInputBytes.Bytes()},
	}

	intInputData := []int32{10, 20, 30}
	intInputBytes := new(bytes.Buffer)
	binary.Write(intInputBytes, binary.LittleEndian, intInputData)
	intTensor := &pb.Tensor{
		Dtype: pb.Tensor_DT_INT32,
		Shape: []int32{1, 3},
		Data:  &pb.Tensor_RawData{RawData: intInputBytes.Bytes()},
	}

	req := &pb.InferenceRequest{
		ModelId:      "my-awesome-model",
		ModelVersion: "1.0",
		Metadata:     map[string]string{"user": "client-go", "request_id": "12345"},
		Inputs:       []*pb.Tensor{floatTensor, intTensor},
	}

	r, err := c.Predict(ctx, req)
	if err != nil {
		log.Fatalf("could not predict: %v", err)
	}

	log.Printf("Inference Response for Model %s (Version %s):", r.GetModelId(), r.GetModelVersion())
	for k, v := range r.GetMetadata() {
		log.Printf("  Metadata: %s = %s", k, v)
	}

	if r.GetErrorMessage() != "" {
		log.Fatalf("Server returned error: %s", r.GetErrorMessage())
	}

	for i, outputTensor := range r.GetOutputs() {
		log.Printf("  Output Tensor %d: dtype=%s, shape=%v", i, outputTensor.GetDtype().String(), outputTensor.GetShape())
		switch outputTensor.GetDtype() {
		case pb.Tensor_DT_FLOAT:
			outputBytes := outputTensor.GetRawData()
			outputFloats := make([]float32, len(outputBytes)/4)
			for j := 0; j < len(outputBytes); j += 4 {
				outputFloats[j/4] = bytesToFloat32(outputBytes[j:j+4])
			}
			log.Printf("    Float Data: %v", outputFloats)
		case pb.Tensor_DT_INT32:
			outputBytes := outputTensor.GetRawData()
			outputInts := make([]int32, len(outputBytes)/4)
			for j := 0; j < len(outputBytes); j += 4 {
				outputInts[j/4] = bytesToInt32(outputBytes[j:j+4])
			}
			log.Printf("    Int32 Data: %v", outputInts)
		default:
			log.Printf("    Unsupported output data type: %s", outputTensor.GetDtype().String())
		}
	}
}
