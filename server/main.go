package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	pb "DistributedAI_Go/inference"
)

type server struct {
	pb.UnimplementedInferenceServiceServer
}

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

// Predict implements inference.InferenceServiceServer
func (s *server) Predict(ctx context.Context, in *pb.InferenceRequest) (*pb.InferenceResponse, error) {
	log.Printf("Received inference request for model: %s, version: %s", in.GetModelId(), in.GetModelVersion())

	response := &pb.InferenceResponse{
		ModelId:      in.GetModelId(),
		ModelVersion: in.GetModelVersion(),
		Metadata:     make(map[string]string),
		Outputs:      []*pb.Tensor{},
	}

	// Copy metadata from request to response
	for k, v := range in.GetMetadata() {
		response.Metadata[k] = v
	}
	response.Metadata["processed_at"] = time.Now().Format(time.RFC3339)

	// Simulate AI model inference based on input tensors
	for i, inputTensor := range in.GetInputs() {
		log.Printf("Processing input tensor %d: dtype=%s, shape=%v", i, inputTensor.GetDtype().String(), inputTensor.GetShape())

		outputTensor := &pb.Tensor{
			Dtype: inputTensor.GetDtype(), // Keep same dtype for simplicity
			Shape: inputTensor.GetShape(), // Keep same shape for simplicity
		}

		switch inputTensor.GetDtype() {
		case pb.Tensor_DT_FLOAT:
			inputBytes := inputTensor.GetRawData()
			processedFloats := make([]float32, len(inputBytes)/4)
			for j := 0; j < len(inputBytes); j += 4 {
				processedFloats[j/4] = bytesToFloat32(inputBytes[j:j+4]) * 2.0 // Dummy inference
			}
			outputBuf := new(bytes.Buffer)
			binary.Write(outputBuf, binary.LittleEndian, processedFloats)
			outputTensor.Data = &pb.Tensor_RawData{RawData: outputBuf.Bytes()}

		case pb.Tensor_DT_INT32:
			inputBytes := inputTensor.GetRawData()
			processedInts := make([]int32, len(inputBytes)/4)
			for j := 0; j < len(inputBytes); j += 4 {
				processedInts[j/4] = bytesToInt32(inputBytes[j:j+4]) + 10 // Dummy inference
			}
			outputBuf := new(bytes.Buffer)
			binary.Write(outputBuf, binary.LittleEndian, processedInts)
			outputTensor.Data = &pb.Tensor_RawData{RawData: outputBuf.Bytes()}

		// Add more cases for other data types as needed
		default:
			response.ErrorMessage = fmt.Sprintf("Unsupported input data type: %s", inputTensor.GetDtype().String())
			return response, nil
		}
		response.Outputs = append(response.Outputs, outputTensor)
	}

	return response, nil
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
