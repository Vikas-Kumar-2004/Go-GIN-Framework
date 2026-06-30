package main

import (
	"context"
	"log"
	"net"

	pb "grpc_tutorial/protoc"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	pb.UnimplementedExampleServer
}

func (s *server) ServerReply(
	ctx context.Context,
	req *pb.HelloRequest,
) (*pb.HelloResponse, error) {
// Server receives: req.SomeString
	log.Println(
		"Received from client:",
		req.SomeString,
	)

	return &pb.HelloResponse{
		Reply: "message sent successfully to server: " +
			req.SomeString,
	}, nil
}

func main() {

	listener, err := net.Listen(
		"tcp",
		":9000",
	)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()


	// tells gRPC: If somebody calls: rpc ServerReply(...) thnuse this Go function: func (s *server) ServerReply(...)
	pb.RegisterExampleServer(
		grpcServer,
		&server{},
	)

	reflection.Register(grpcServer)

	log.Println("gRPC server running on :9000")

	if err := grpcServer.Serve(
		listener,
	); err != nil {
		log.Fatal(err)
	}
}